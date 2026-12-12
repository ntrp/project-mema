package jobs

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"media-manager/internal/subtitleformats"
	mediatools "media-manager/internal/tools"
)

func runSubtitleExtractCommand(ctx context.Context, inputPath string, subtitleIndex int, outputPath string) error {
	return publishSubtitle(outputPath, func(path string) error {
		args := []string{"-y", "-i", inputPath, "-map", fmt.Sprintf("0:s:%d", subtitleIndex)}
		if subtitleformats.Normalize(filepath.Ext(outputPath)) == "pgs" {
			args = append(args, "-c:s", "copy")
		}
		_, err := mediatools.RunOutput(ctx, mediatools.CommandSpec{
			Name:           "ffmpeg",
			Args:           append(args, path),
			Timeout:        30 * time.Minute,
			MaxOutputBytes: 16 * 1024,
			MaxStderrBytes: 64 * 1024,
		})
		return err
	})
}

func writeSubtitleContent(target string, content []byte) error {
	return publishSubtitle(target, func(path string) error {
		return os.WriteFile(path, content, 0o644)
	})
}

// Publish only complete output. A failed ffmpeg run may already have written data.
func publishSubtitle(target string, write func(string) error) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	path, cleanup, err := tempOutputPath(target)
	if err != nil {
		return err
	}
	defer cleanup()
	if err := write(path); err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Size() == 0 {
		return fmt.Errorf("subtitle output is empty")
	}
	if err := os.Chmod(path, 0o644); err != nil {
		return err
	}
	return replaceMediaFile(path, target)
}
