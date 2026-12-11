package httpapi

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"slices"

	"media-manager/internal/storage"
)

func (s *Server) GetSetup(w http.ResponseWriter, r *http.Request) {
	state, err := s.settings.GetSetupState(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "setup_status_failed", "Could not load setup status")
		return
	}
	showSteps := false
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		session, valid := s.sessionFromCookie(r, cookie.Value)
		showSteps = valid && session.user.Role == UserRoleAdmin
	}
	s.writeSetupState(w, state, showSteps)
}

func (s *Server) BootstrapSetup(w http.ResponseWriter, r *http.Request) {
	// Requiring JSON prevents a cross-origin HTML form from claiming bootstrap.
	if contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); contentType != "application/json" {
		writeError(w, http.StatusBadRequest, "bad_request", "Bootstrap requires an application/json request")
		return
	}
	var body LoginRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	input, ok := userCreateInput(w, UserCreateRequest{Username: body.Username, Password: body.Password, Role: UserRoleAdmin})
	if !ok {
		return
	}
	sessionID, err := newSessionID()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "session_create_failed", "Could not create session")
		return
	}
	expiresAt := s.now().Add(s.cfg.SessionTTL).UTC()
	switch err := s.settings.BootstrapAdmin(r.Context(), input.Username, *input.Password, sessionID, expiresAt); {
	case errors.Is(err, storage.ErrBootstrapClosed):
		writeError(w, http.StatusConflict, "bootstrap_closed", "The first administrator has already been created")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "bootstrap_failed", "Could not create the first administrator")
	default:
		http.SetCookie(w, s.sessionCookie(sessionID, expiresAt))
		w.WriteHeader(http.StatusNoContent)
	}
}

func (s *Server) CompleteSetup(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	ctx := r.Context()
	state, err := s.settings.UpdateSetupState(ctx, func(settings *storage.SettingsStore, state storage.SetupState) (bool, json.RawMessage, error) {
		if state.Completed {
			return true, nil, nil
		}
		steps, err := s.setupSteps(ctx, settings)
		if err != nil {
			return false, nil, err
		}
		return saveSetupSteps(steps, s.setupChecks())
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "setup_complete_failed", "Could not save setup checks; try again")
		return
	}
	s.writeSetupState(w, state, true)
}

var errSetupStepConflict = errors.New("setup is already complete")

func (s *Server) AdvanceSetupStep(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	var body struct {
		Id   string `json:"id"`
		Skip *bool  `json:"skip"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	checks := s.setupChecks()
	requested := -1
	for i, check := range checks {
		if check.id == body.Id {
			requested = i
			break
		}
	}
	if requested < 0 || body.Skip == nil {
		writeError(w, http.StatusBadRequest, "invalid_setup_step", "A known setup step and skip flag are required")
		return
	}
	check, skip := checks[requested], *body.Skip
	if skip && !check.optional {
		writeError(w, http.StatusBadRequest, "setup_step_required", "This setup step cannot be skipped")
		return
	}
	ctx := r.Context()
	state, err := s.settings.UpdateSetupState(ctx, func(settings *storage.SettingsStore, state storage.SetupState) (bool, json.RawMessage, error) {
		if state.Completed {
			return false, nil, errSetupStepConflict
		}
		byID, err := incompleteSetupSteps(state, checks)
		if err != nil {
			return false, nil, err
		}
		step := SetupStep{Id: check.id, Message: "Skipped"}
		if !skip {
			step = check.run(ctx, settings)
		}
		step.Skipped = &skip
		byID[check.id] = step
		steps := orderedSetupSteps(byID, checks)
		// Recheck earlier passes against current settings before committing completion.
		if setupStepsPassed(steps, checks) {
			for i, previous := range steps {
				if previous.Id != check.id && !setupStepSkipped(previous) {
					steps[i] = checks[i].run(ctx, settings)
					steps[i].Skipped = new(bool)
				}
			}
		}
		return saveSetupSteps(steps, checks)
	})
	switch {
	case errors.Is(err, errSetupStepConflict):
		writeError(w, http.StatusConflict, "setup_step_conflict", "Setup is already complete; reload setup status")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "setup_step_failed", "Could not save the setup step; try again")
	default:
		s.writeSetupState(w, state, true)
	}
}

func (s *Server) ResetSetup(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	if err := s.settings.ResetSetupState(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "setup_reset_failed", "Could not reset setup")
		return
	}
	s.writeSetupState(w, storage.SetupState{}, false)
}

func saveSetupSteps(steps []SetupStep, checks []setupCheck) (bool, json.RawMessage, error) {
	encoded, err := json.Marshal(steps)
	return setupStepsPassed(steps, checks), encoded, err
}

func setupStepsPassed(steps []SetupStep, checks []setupCheck) bool {
	if len(steps) != len(checks) {
		return false
	}
	for i, step := range steps {
		check := checks[i]
		if step.Id != check.id || (!step.Ok && !(check.optional && setupStepSkipped(step))) {
			return false
		}
	}
	return true
}

func setupStepSkipped(step SetupStep) bool {
	return step.Skipped != nil && *step.Skipped
}

func incompleteSetupSteps(state storage.SetupState, checks []setupCheck) (map[string]SetupStep, error) {
	var steps []SetupStep
	if err := json.Unmarshal(state.Steps, &steps); err != nil {
		return nil, err
	}
	byID := make(map[string]SetupStep, len(steps))
	oldLibrary := false
	for _, step := range steps {
		// The old wizard placed roots after TMDB and checked path mappings separately.
		_, tmdbSeen := byID["tmdb"]
		oldLibrary = oldLibrary || step.Id == "pathMappings" || (step.Id == "roots" && tmdbSeen)
		byID[step.Id] = step
	}
	if oldLibrary {
		delete(byID, "roots")
	}
	for _, check := range checks {
		if !check.optional && setupStepSkipped(byID[check.id]) {
			delete(byID, check.id)
		}
	}
	return byID, nil
}

func orderedSetupSteps(byID map[string]SetupStep, checks []setupCheck) []SetupStep {
	steps := make([]SetupStep, 0, len(checks))
	for _, check := range checks {
		if step, ok := byID[check.id]; ok {
			steps = append(steps, step)
		}
	}
	return steps
}

func (s *Server) writeSetupState(w http.ResponseWriter, state storage.SetupState, showSteps bool) {
	status := SetupStatus{BootstrapRequired: state.BootstrapRequired, Completed: state.Completed, Steps: []SetupStep{}}
	var err error
	if showSteps && state.Completed {
		// Keep historical outcomes without rechecking completed installations.
		err = json.Unmarshal(state.Steps, &status.Steps)
		status.Steps = slices.DeleteFunc(status.Steps, func(step SetupStep) bool { return step.Id == "database" })
	} else if showSteps {
		checks := s.setupChecks()
		var byID map[string]SetupStep
		byID, err = incompleteSetupSteps(state, checks)
		status.Steps = orderedSetupSteps(byID, checks)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "setup_status_failed", "Could not load setup checks")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, status)
}
