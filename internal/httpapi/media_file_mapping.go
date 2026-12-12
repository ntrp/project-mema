package httpapi

import (
	"os"
	"path/filepath"
	"strings"

	"media-manager/internal/delivery"
	"media-manager/internal/storage"
	"media-manager/internal/subtitleformats"
)

func mediaFileInfoResponses(
	item storage.MediaItem,
) *[]MediaFileInfo {
	paths := item.FilePaths
	files := make([]MediaFileInfo, 0, len(paths))
	for _, path := range paths {
		file := MediaFileInfo{Path: path, Status: MediaFileInfoStatusMissing}
		fileID := storage.MediaItemFileID(item, path)
		file.FileId = &fileID
		external := externalSubtitleLanguagesForPath(item.ExternalSubtitles, item.Sidecars, path)
		tracks := []MediaFileTrack{}
		otherFiles := []MediaFileOtherFile{}
		if stat, err := os.Stat(path); err == nil && !stat.IsDir() {
			file.Status = MediaFileInfoStatusAvailable
			size := stat.Size()
			file.SizeBytes = &size
			probe := delivery.Probe(mediaFileProbePath(path))
			tracks = mediaFileTracksFromDelivery(probe.Tracks)
			chapters := mediaFileChaptersFromDelivery(probe.Chapters)
			hydrateFileTrackIDs(item, path, tracks)
			hydrateTrackProvenance(path, tracks, item.ComponentProvenance)
			if len(chapters) > 0 {
				file.Chapters = &chapters
			}
		}
		file.SubtitleSatisfaction = mediaFileSubtitleSatisfaction(tracks, item.SubtitleTargets, item.SubtitleMode, external)
		if file.Status == MediaFileInfoStatusAvailable {
			otherFiles = mediaFileOtherFiles(item.ID, path, paths, item.SubtitleTargets, item.SubtitleMode, item.ExternalSubtitles, item.Sidecars, file.SubtitleSatisfaction)
		}
		applyMediaFileRequirementStates(&file, item, tracks, otherFiles)
		if len(tracks) > 0 {
			file.Tracks = &tracks
		}
		if len(otherFiles) > 0 {
			file.OtherFiles = &otherFiles
		}
		rollup := mediaFileRollupSummary(file.Status)
		targetSatisfaction := targetSatisfactionSummaryResponse(nil, nil)
		file.Rollup = &rollup
		file.TargetSatisfaction = &targetSatisfaction
		files = append(files, file)
	}
	return &files
}

func mediaFileProbePath(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return absolute
}

func mediaFileSubtitleSatisfaction(
	tracks []MediaFileTrack,
	targets []storage.MediaProfileSubtitleTarget,
	subtitleMode string,
	external map[string][]string,
) *MediaFileSubtitleSatisfaction {
	if len(targets) == 0 {
		return &MediaFileSubtitleSatisfaction{
			Mode:             mediaFileSubtitleMode(subtitleMode),
			State:            MediaFileSubtitleSatisfactionStateIgnored,
			WantedLanguages:  []string{},
			MatchedLanguages: []string{},
			MissingLanguages: []string{},
		}
	}
	embedded := mediaFileSubtitleLanguageSet(tracks)
	wanted := make([]string, 0, len(targets))
	matched := []string{}
	missing := []string{}
	seenTargets := map[string]struct{}{}
	for _, target := range targets {
		language := languageMatchKey(target.LanguageID)
		if language == "" {
			continue
		}
		if _, ok := seenTargets[language]; ok {
			continue
		}
		seenTargets[language] = struct{}{}
		wanted = append(wanted, target.LanguageID)
		if subtitleTargetSatisfied(target, subtitleMode, embedded, external) {
			matched = append(matched, target.LanguageID)
			continue
		}
		missing = append(missing, target.LanguageID)
	}
	state := MediaFileSubtitleSatisfactionStateSatisfied
	if len(missing) > 0 {
		state = MediaFileSubtitleSatisfactionStateMissing
	}
	return &MediaFileSubtitleSatisfaction{
		Mode:             mediaFileSubtitleMode(subtitleMode),
		State:            state,
		WantedLanguages:  wanted,
		MatchedLanguages: matched,
		MissingLanguages: missing,
	}
}

func mediaFileSubtitleMode(value string) MediaProfileSubtitleMode {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case string(MediaProfileSubtitleModeEmbedded):
		return MediaProfileSubtitleModeEmbedded
	case string(MediaProfileSubtitleModeExternal):
		return MediaProfileSubtitleModeExternal
	default:
		return MediaProfileSubtitleModeMixed
	}
}

func subtitleTargetSatisfied(
	target storage.MediaProfileSubtitleTarget,
	subtitleMode string,
	embedded map[string][]string,
	external map[string][]string,
) bool {
	language := languageMatchKey(target.LanguageID)
	embeddedOK := subtitleFormatsSatisfyTarget(embedded[language], target.Formats)
	externalOK := subtitleFormatsSatisfyTarget(external[language], target.Formats)
	switch subtitleMode {
	case "embedded":
		return embeddedOK
	case "external":
		return externalOK
	default:
		return embeddedOK || externalOK
	}
}

func mediaFileSubtitleLanguageSet(tracks []MediaFileTrack) map[string][]string {
	languages := map[string][]string{}
	for _, track := range tracks {
		if track.Type != Subtitle {
			continue
		}
		language := languageMatchKey(optionalStringValue(track.Language))
		if language != "" {
			languages[language] = append(languages[language], strings.ToLower(strings.TrimSpace(optionalStringValue(track.Codec))))
		}
	}
	return languages
}

func subtitleFormatsSatisfyTarget(candidateFormats []string, targetFormats []string) bool {
	for _, candidate := range candidateFormats {
		if subtitleformats.AnyMatch(targetFormats, candidate) {
			return true
		}
	}
	return false
}

func languageSet(values []string) map[string]struct{} {
	languages := map[string]struct{}{}
	for _, value := range values {
		language := languageMatchKey(value)
		if language != "" {
			languages[language] = struct{}{}
		}
	}
	return languages
}

func externalSubtitleLanguagesForPath(
	subtitles []storage.MediaItemSubtitle,
	sidecars []storage.MediaItemSidecar,
	path string,
) map[string][]string {
	formats := map[string][]string{}
	add := func(language, format, path string) {
		if key := languageMatchKey(language); key != "" {
			formats[key] = append(formats[key], subtitleformats.FileFormat(format, path))
		}
	}
	for _, subtitle := range subtitles {
		if sameSubtitleMediaBase(subtitle.FilePath, path) {
			add(subtitle.LanguageID, subtitle.Format, subtitle.FilePath)
		}
	}
	for _, sidecar := range sidecars {
		if sidecar.MediaFilePath == path && sidecar.SidecarType == storage.MediaSidecarSubtitle &&
			otherFileStatus(sidecar.FilePath) == MediaFileOtherFileStatusAvailable {
			add(optionalStringValue(sidecar.LanguageID), optionalStringValue(sidecar.Format), sidecar.FilePath)
		}
	}
	for _, sidecar := range storage.MediaSidecarsForFile(path) {
		if sidecar.Type == storage.MediaSidecarSubtitle {
			add(sidecar.LanguageID, sidecar.Format, sidecar.Path)
		}
	}
	return formats
}

func sameSubtitleMediaBase(subtitlePath string, mediaPath string) bool {
	subtitleBase := strings.TrimSuffix(filepath.Base(subtitlePath), filepath.Ext(subtitlePath))
	mediaBase := strings.TrimSuffix(filepath.Base(mediaPath), filepath.Ext(mediaPath))
	return strings.HasPrefix(strings.ToLower(subtitleBase), strings.ToLower(mediaBase)+".")
}

func optionalStringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
