package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"media-manager/internal/storage"
)

func (s *Server) GetProfile(w http.ResponseWriter, r *http.Request) {
	currentSession, ok := s.requireSession(w, r)
	if !ok {
		return
	}
	profile, err := s.settings.GetUserProfile(r.Context(), currentSession.userID())
	if err != nil {
		writeUserError(w, err, "Could not load profile")
		return
	}
	writeJSON(w, http.StatusOK, userProfileResponse(profile))
}

func (s *Server) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	currentSession, ok := s.requireSession(w, r)
	if !ok {
		return
	}

	var body UserProfileUpdateRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	input, valid := userProfileInput(w, body)
	if !valid {
		return
	}

	profile, err := s.settings.UpdateUserProfile(r.Context(), currentSession.userID(), input)
	if err != nil {
		writeUserError(w, err, "Could not update profile")
		return
	}
	writeJSON(w, http.StatusOK, userProfileResponse(profile))
}

func (s *Server) GetProfileTour(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	current, ok := s.requireSession(w, r)
	if !ok {
		return
	}
	tour, err := s.settings.GetUserTour(r.Context(), current.userID())
	writeProfileTour(w, tour, err)
}

func (s *Server) UpdateProfileTour(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	current, ok := s.requireSession(w, r)
	if !ok {
		return
	}
	var body TourState
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&body) != nil || decoder.Decode(new(any)) != io.EOF ||
		!body.Status.Valid() || body.Step < 1 || body.Step > 5 || (body.Status == TourCompleted && body.Step != 5) {
		writeError(w, http.StatusBadRequest, "invalid_tour", "Invalid tour step or status")
		return
	}
	tour, err := s.settings.UpdateUserTour(r.Context(), current.userID(), storage.UserTour{
		Step: body.Step, Status: string(body.Status),
	})
	writeProfileTour(w, tour, err)
}

func writeProfileTour(w http.ResponseWriter, tour storage.UserTour, err error) {
	if errors.Is(err, storage.ErrNotFound) {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Session expired or invalid")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "tour_failed", "Could not access tour progress")
		return
	}
	writeJSON(w, http.StatusOK, TourState{Step: tour.Step, Status: TourStateStatus(tour.Status)})
}

func userProfileInput(
	w http.ResponseWriter,
	request UserProfileUpdateRequest,
) (storage.UserProfileInput, bool) {
	displayName := strings.TrimSpace(request.DisplayName)
	pictureURL := strings.TrimSpace(request.PictureUrl)
	if len(displayName) > 200 {
		writeError(w, http.StatusBadRequest, "invalid_display_name", "Name must be 200 characters or fewer")
		return storage.UserProfileInput{}, false
	}
	if len(pictureURL) > 2000 {
		writeError(w, http.StatusBadRequest, "invalid_picture_url", "Picture URL must be 2000 characters or fewer")
		return storage.UserProfileInput{}, false
	}
	return storage.UserProfileInput{DisplayName: displayName, PictureURL: pictureURL}, true
}

func userProfileResponse(profile storage.UserProfile) UserProfile {
	return UserProfile{
		Id:          openapi_types.UUID(profile.ID),
		Username:    profile.Username,
		DisplayName: profile.DisplayName,
		PictureUrl:  profile.PictureURL,
		Role:        UserRole(profile.Role),
		UpdatedAt:   profile.UpdatedAt,
	}
}

func userSummaryFromProfile(profile storage.UserProfile) UserSummary {
	return UserSummary{
		Id:          openapi_types.UUID(profile.ID),
		Username:    profile.Username,
		DisplayName: optionalString(profile.DisplayName),
		PictureUrl:  optionalString(profile.PictureURL),
		Role:        UserRole(profile.Role),
	}
}
