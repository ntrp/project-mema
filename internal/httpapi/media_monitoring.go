package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"media-manager/internal/storage"
)

func (s *Server) SetEpisodeNumberOverride(w http.ResponseWriter, r *http.Request, id, seasonID, episodeID ResourceId) {
	var body EpisodeNumberOverrideInput
	if !s.authorizeAnimeChange(w, r, &body) {
		return
	}
	item, err := s.settings.SetEpisodeNumberOverride(r.Context(), id, storage.EpisodeNumberOverride{
		SeasonID: seasonID, EpisodeID: episodeID, SeasonNumber: body.SeasonNumber,
		EpisodeNumber: body.EpisodeNumber, AbsoluteNumber: body.AbsoluteNumber, Note: body.Note,
	})
	writeEpisodeNumberChange(w, item, err)
}

func (s *Server) ClearEpisodeNumberOverride(w http.ResponseWriter, r *http.Request, id, seasonID, episodeID ResourceId) {
	if !s.authorizeAnimeChange(w, r, nil) {
		return
	}
	item, err := s.settings.ClearEpisodeNumberOverride(r.Context(), id, seasonID, episodeID)
	writeEpisodeNumberChange(w, item, err)
}

func writeEpisodeNumberChange(w http.ResponseWriter, item storage.MediaItem, err error) {
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, mediaItemResponse(item))
	case errors.Is(err, storage.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_episode_numbering", "Choose either a season and episode or an absolute number for an anime series episode.")
	case errors.Is(err, storage.ErrNotFound):
		writeError(w, http.StatusNotFound, "episode_not_found", "Episode not found in this series and season.")
	default:
		writeError(w, http.StatusInternalServerError, "episode_numbering_failed", "Could not update episode numbering.")
	}
}

func applySeriesMonitoring(input storage.MediaItemInput) storage.MediaItemInput {
	if input.Type != "serie" {
		return input
	}
	input.MonitorMode = seriesMonitorMode(input.MonitorMode)
	today := time.Now().Truncate(24 * time.Hour)
	for seasonIndex := range input.Seasons {
		seasonNumber := seasonNumberFromName(input.Seasons[seasonIndex].Name)
		special := seasonNumber == 0 || strings.Contains(strings.ToLower(input.Seasons[seasonIndex].Name), "special")
		seasonMonitored := seasonMatchesMonitor(input.MonitorMode, special, input.Seasons[seasonIndex].AirDate, today)
		for episodeIndex := range input.Seasons[seasonIndex].Episodes {
			episode := &input.Seasons[seasonIndex].Episodes[episodeIndex]
			episode.Monitored = episodeMatchesMonitor(input.MonitorMode, special, episode.AirDate, today)
			seasonMonitored = seasonMonitored || episode.Monitored
		}
		input.Seasons[seasonIndex].Monitored = seasonMonitored
	}
	return input
}

func seriesMonitorMode(value string) string {
	switch value {
	case "none", "all_episodes", "future_episodes", "missing_episodes", "existing_episodes", "no_specials":
		return value
	default:
		return "all_episodes"
	}
}

func seasonMatchesMonitor(mode string, special bool, airDate *string, today time.Time) bool {
	switch mode {
	case "all_episodes", "missing_episodes":
		return true
	case "no_specials":
		return !special
	case "future_episodes":
		return dateAfter(airDate, today)
	default:
		return false
	}
}

func episodeMatchesMonitor(mode string, special bool, airDate *string, today time.Time) bool {
	switch mode {
	case "all_episodes", "missing_episodes":
		return true
	case "no_specials":
		return !special
	case "future_episodes":
		return dateAfter(airDate, today)
	default:
		return false
	}
}

func dateAfter(value *string, today time.Time) bool {
	if value == nil {
		return false
	}
	airDate, err := time.Parse("2006-01-02", *value)
	return err == nil && airDate.After(today)
}

func seasonNumberFromName(value string) int {
	parts := strings.Fields(value)
	if len(parts) == 0 {
		return -1
	}
	number, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		return -1
	}
	return number
}
