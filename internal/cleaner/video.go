package cleaner

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// CleanVideo scrubs metadata from a video file using ffmpeg.
func CleanVideo(inputPath string, outputDir string, pad bool, nuke bool) (string, error) {
	if !commandExists("ffmpeg") {
		return "", fmt.Errorf("ffmpeg not found in PATH")
	}

	if nuke && !commandExists("exiftool") {
		return "", fmt.Errorf("exiftool not found in PATH")
	}

	if outputDir == "" {
		outputDir = "clean"
		_ = os.Mkdir(outputDir, 0755)
	} else {
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return "", fmt.Errorf("failed to create output dir: %w", err)
		}
	}

	ext := filepath.Ext(inputPath)
	newFilename := generateSafeFilename(outputDir, ext)

	cmd := exec.Command("ffmpeg", "-i", inputPath, "-map_metadata", "-1", "-c:v", "copy", "-c:a", "copy", newFilename)
	if err := cmd.Run(); err != nil {
		return "", err
	}

	if nuke {
		cmd := exec.Command("exiftool", "-all=", "-overwrite_original", newFilename)
		if err := cmd.Run(); err != nil {
			return "", err
		}
	}

	if err := randomizeTimestamp(newFilename); err != nil {
		fmt.Printf("Warning: Could not randomize timestamp: %v\n", err)
	}

	if pad {
		if err := padFileToStandardSize(newFilename); err != nil {
			fmt.Printf("Warning: Padding failed: %v\n", err)
		}
	}

	return newFilename, nil
}
