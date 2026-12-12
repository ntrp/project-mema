package jobs

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"

	"media-manager/internal/events"
	"media-manager/internal/mediafacts"
	"media-manager/internal/satisfaction"
	"media-manager/internal/storage"
	"media-manager/internal/subtitleformats"
	"media-manager/internal/targets"
	mediatools "media-manager/internal/tools"
)

func executeSubtitleFulfillmentOperation(
	ctx context.Context,
	settings *storage.SettingsStore,
	eventBroker *events.Broker,
	operation targets.OperationType,
	item storage.MediaItem,
	args FulfillmentActionArgs,
) error {
	switch operation {
	case targets.OperationSubtitleExtraction, targets.OperationSubtitleConversion:
		return executeSubtitleOutput(ctx, settings, eventBroker, item, args, operation)
	case targets.OperationSubtitleEmbed:
		return executeSubtitleEmbed(ctx, settings, eventBroker, item, args)
	default:
		return fmt.Errorf("unsupported subtitle operation %s", operation)
	}
}

func executeSubtitleOutput(
	ctx context.Context,
	settings *storage.SettingsStore,
	eventBroker *events.Broker,
	item storage.MediaItem,
	args FulfillmentActionArgs,
	operation targets.OperationType,
) error {
	track, hasTrack := subtitleTrackCandidate(item, args)
	retention := storage.SubtitleRetentionExternal
	message := "Subtitle extraction complete"
	if operation == targets.OperationSubtitleConversion {
		if args.TrackID == "" {
			explicit := args.OtherFileID != "" || args.ExternalSubtitleID != ""
			if subtitle, ok := externalSubtitleCandidate(item, args); ok {
				format, err := subtitleFileOutputFormat(item, subtitle)
				if err == nil {
					return convertExternalSubtitle(ctx, settings, eventBroker, item, subtitle, args.FilePath, format)
				}
				if explicit || !hasTrack {
					return err
				}
			} else if explicit {
				return fmt.Errorf("subtitle sidecar not found")
			}
		}
		retention = subtitleRetentionModeForProfile(item.SubtitleMode)
		message = "Subtitle conversion complete"
	}
	if !hasTrack {
		return fmt.Errorf("subtitle track not found")
	}
	language := stringPtrValue(track.LanguageID)
	format, err := subtitleOutputFormat(item, language, subtitleformats.TrackFormat(track.Format, track.Codec))
	if err != nil {
		return err
	}
	outputPath := subtitleSidecarPath(track.FilePath, language, format)
	if err := runSubtitleExtractCommand(ctx, track.FilePath, subtitleOrdinal(item, track), outputPath); err != nil {
		return err
	}
	if err := recordGeneratedSubtitle(ctx, settings, item, outputPath, language, format, retention); err != nil {
		return err
	}
	recordJobProgress(ctx, settings, eventBroker, progressInt32(100), message)
	return nil
}

func executeSubtitleEmbed(
	ctx context.Context,
	settings *storage.SettingsStore,
	eventBroker *events.Broker,
	item storage.MediaItem,
	args FulfillmentActionArgs,
) error {
	subtitle, ok := externalSubtitleCandidate(item, args)
	if !ok {
		return fmt.Errorf("subtitle merge target not found")
	}
	if _, err := subtitleFileOutputFormat(item, subtitle); err != nil {
		return err
	}
	outputPath, cleanup, err := tempOutputPath(args.FilePath)
	if err != nil {
		return err
	}
	defer cleanup()
	subtitleIndex := outputSubtitleIndex(item, args.FilePath)
	if err := runSubtitleEmbedCommand(ctx, args.FilePath, subtitle.FilePath, outputPath, subtitle.LanguageID, subtitleIndex); err != nil {
		return err
	}
	if err := replaceMediaFile(outputPath, args.FilePath); err != nil {
		return err
	}
	if err := settings.RemoveExternalSubtitleAfterEmbed(ctx, item.ID, subtitle.ID, subtitle.FilePath); err != nil {
		return err
	}
	if _, err := settings.RescanMediaItemFiles(ctx, item.ID); err != nil {
		return fmt.Errorf("rescan media after subtitle merge: %w", err)
	}
	if err := persistLiveMediaFileFact(ctx, settings, item, args.FilePath); err != nil {
		return fmt.Errorf("refresh media facts after subtitle merge: %w", err)
	}
	publishSystemEvent(ctx, settings, eventBroker, jobEventInfo, "media", "Media file refreshed after subtitle merge", map[string]any{
		"mediaItemId": item.ID.String(),
		"title":       item.Title,
		"filePath":    args.FilePath,
		"languageId":  subtitle.LanguageID,
	})
	recordJobProgress(ctx, settings, eventBroker, progressInt32(100), "Subtitle merge complete")
	return nil
}

func convertExternalSubtitle(
	ctx context.Context,
	settings *storage.SettingsStore,
	eventBroker *events.Broker,
	item storage.MediaItem,
	subtitle storage.MediaItemSubtitle,
	mediaPath, targetFormat string,
) error {
	content, err := os.ReadFile(subtitle.FilePath)
	if err != nil {
		return err
	}
	converted, format, err := convertSubtitleContent(content, targetFormat)
	if err != nil {
		return err
	}
	outputPath := subtitleSidecarPath(firstNonEmpty(mediaPath, subtitle.FilePath), subtitle.LanguageID, format)
	if err := writeSubtitleContent(outputPath, converted); err != nil {
		return err
	}
	if err := recordGeneratedSubtitle(ctx, settings, item, outputPath, subtitle.LanguageID, format, subtitle.RetentionMode); err != nil {
		return err
	}
	recordJobProgress(ctx, settings, eventBroker, progressInt32(100), "Subtitle conversion complete")
	return nil
}

func runSubtitleEmbedCommand(ctx context.Context, mediaPath string, subtitlePath string, outputPath string, languageID string, subtitleIndex int) error {
	args := []string{"-y", "-i", mediaPath, "-i", subtitlePath, "-map", "0", "-map", "1:0", "-c", "copy"}
	if language := ffmpegSubtitleLanguageTag(languageID); language != "" {
		args = append(args, fmt.Sprintf("-metadata:s:s:%d", subtitleIndex), "language="+language)
	}
	args = append(args, outputPath)
	_, err := mediatools.RunOutput(ctx, mediatools.CommandSpec{
		Name:           "ffmpeg",
		Args:           args,
		Timeout:        2 * time.Hour,
		MaxOutputBytes: 16 * 1024,
		MaxStderrBytes: 128 * 1024,
	})
	return err
}

func recordGeneratedSubtitle(ctx context.Context, settings *storage.SettingsStore, item storage.MediaItem, path string, languageID string, format string, retention storage.SubtitleRetentionMode) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	_, err = settings.UpsertMediaItemSubtitle(ctx, storage.MediaItemSubtitleInput{
		MediaItemID:   item.ID,
		LanguageID:    languageID,
		Format:        format,
		FilePath:      path,
		ProviderName:  "local",
		SizeBytes:     progressInt64(info.Size()),
		RetentionMode: retention,
	})
	return err
}

func subtitleTrackCandidate(item storage.MediaItem, args FulfillmentActionArgs) (storage.MediaFileTrackFact, bool) {
	var fallback storage.MediaFileTrackFact
	found := false
	for _, fact := range item.FileFacts {
		if args.FilePath != "" && fact.FilePath != args.FilePath {
			continue
		}
		for _, track := range fact.Tracks {
			if track.TrackType != "subtitle" || !fulfillmentLanguageMatches(args, stringPtrValue(track.LanguageID)) {
				continue
			}
			if args.TrackID != "" && args.TrackID != track.ID.String() {
				continue
			}
			if args.TrackID == "" {
				if _, err := subtitleOutputFormat(item, stringPtrValue(track.LanguageID), subtitleformats.TrackFormat(track.Format, track.Codec)); err != nil {
					fallback, found = track, true
					continue
				}
			}
			return track, true
		}
	}
	return fallback, found
}

func externalSubtitleCandidate(item storage.MediaItem, args FulfillmentActionArgs) (storage.MediaItemSubtitle, bool) {
	var fallback storage.MediaItemSubtitle
	found := false
	usable := func(subtitle storage.MediaItemSubtitle) bool {
		_, err := subtitleFileOutputFormat(item, subtitle)
		if err == nil || args.OtherFileID != "" || args.ExternalSubtitleID != "" {
			return true
		}
		fallback, found = subtitle, true
		return false
	}
	for _, subtitle := range item.ExternalSubtitles {
		if args.ExternalSubtitleID != "" && subtitle.ID.String() != args.ExternalSubtitleID {
			continue
		}
		if !fulfillmentLanguageMatches(args, subtitle.LanguageID) || !sameMediaBase(subtitle.FilePath, args.FilePath) {
			continue
		}
		if (args.OtherFileID == "" || args.OtherFileID == subtitle.ID.String()) && usable(subtitle) {
			return subtitle, true
		}
	}
	for _, sidecar := range item.Sidecars {
		if args.ExternalSubtitleID != "" || !sidecarMatchesArgs(item.ID, sidecar, args) {
			continue
		}
		subtitle := storage.MediaItemSubtitle{
			MediaItemID: item.ID, LanguageID: stringPtrValue(sidecar.LanguageID),
			Format: stringPtrValue(sidecar.Format), FilePath: sidecar.FilePath,
			Selected: true, RetentionMode: subtitleRetentionModeForProfile(item.SubtitleMode),
		}
		if usable(subtitle) {
			return subtitle, true
		}
	}
	return fallback, found
}

func sidecarMatchesArgs(mediaItemID uuid.UUID, sidecar storage.MediaItemSidecar, args FulfillmentActionArgs) bool {
	if sidecar.SidecarType != storage.MediaSidecarSubtitle || sidecar.MediaFilePath != args.FilePath {
		return false
	}
	if !fulfillmentLanguageMatches(args, stringPtrValue(sidecar.LanguageID)) {
		return false
	}
	synthetic := mediafacts.OtherFileID(mediaItemID, args.FilePath, sidecar.FilePath, string(storage.MediaSidecarSubtitle)).String()
	return args.OtherFileID == "" || args.OtherFileID == sidecar.ID.String() || args.OtherFileID == synthetic
}

func fulfillmentLanguageMatches(args FulfillmentActionArgs, languageID string) bool {
	return args.LanguageID == "" || satisfaction.LanguageMatches(languageID, args.LanguageID)
}

func subtitleOrdinal(item storage.MediaItem, selected storage.MediaFileTrackFact) int {
	index := 0
	for _, fact := range item.FileFacts {
		if fact.FilePath != selected.FilePath {
			continue
		}
		for _, track := range fact.Tracks {
			if track.TrackType != "subtitle" {
				continue
			}
			if track.ID == selected.ID {
				return index
			}
			index++
		}
	}
	return 0
}

func progressInt32(value int32) *int32 { return &value }

func progressInt64(value int64) *int64 { return &value }
