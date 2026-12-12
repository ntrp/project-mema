package storage

import (
	"context"

	"github.com/google/uuid"
)

func (s *SettingsStore) MediaItemFilePath(ctx context.Context, id uuid.UUID, filePath string) (string, error) {
	item, err := s.GetMediaItem(ctx, id)
	if err != nil {
		return "", err
	}
	return mediaItemFileTarget(item, filePath)
}

func (s *SettingsStore) MediaItemFilePathByID(ctx context.Context, mediaID, fileID uuid.UUID) (string, error) {
	item, err := s.GetMediaItem(ctx, mediaID)
	if err != nil {
		return "", err
	}
	for _, path := range item.FilePaths {
		// A scan can publish a playback URL before the first probe stores
		// its own ID. Keep that URL valid while the item still lists the path.
		if MediaItemFileID(item, path) == fileID || fallbackFileID(item.ID, path) == fileID {
			return mediaItemFileTarget(item, path)
		}
	}
	return "", ErrNotFound
}

func MediaItemFileID(item MediaItem, path string) uuid.UUID {
	for _, fact := range item.FileFacts {
		if fact.FilePath == path {
			return fact.ID
		}
	}
	return fallbackFileID(item.ID, path)
}

func fallbackFileID(mediaID uuid.UUID, path string) uuid.UUID {
	return uuid.NewSHA1(mediaID, []byte(path))
}
