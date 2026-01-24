package cleaner

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/disintegration/imaging"
)

// CleanImage takes an input file path and an output directory.
// It returns the path to the cleaned file or an error.
func CleanImage(inputPath string, outputDir string, pad bool) (string, error) {
	srcImage, err := imaging.Open(inputPath)
	if err != nil {
		return "", fmt.Errorf("failed to open image: %w", err)
	}

	if outputDir == "" {
		outputDir = "clean"
		_ = os.Mkdir(outputDir, 0755)
	} else {
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return "", fmt.Errorf("failed to create output dir: %w", err)
		}
	}

	ext := strings.ToLower(filepath.Ext(inputPath))
	var newFilename string

	if ext == ".png" {
		newFilename = generateSafeFilename(outputDir, ".png")
		err = savePNG(newFilename, srcImage)
	} else {
		newFilename = generateSafeFilename(outputDir, ".jpg")
		err = saveJPG(newFilename, srcImage)
	}

	if err != nil {
		return "", fmt.Errorf("failed to save image: %w", err)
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

// save JPEG without metadata
func saveJPG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	return jpeg.Encode(f, img, &jpeg.Options{Quality: 100})
}

// save PNG without metadata
func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	return png.Encode(f, img)
}