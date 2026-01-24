package cleaner

import (
	"fmt"
	"os"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)


func CleanPDF(inputPath string, outputDir string, pad bool) (string, error) {
	if outputDir == "" {
		outputDir = "clean"
		_ = os.Mkdir(outputDir, 0755)
	} else {
		_ = os.MkdirAll(outputDir, 0755)
	}

	outputPath := generateSafeFilename(outputDir, ".pdf")

	conf := model.NewDefaultConfiguration()
	conf.ValidationMode = model.ValidationRelaxed

	err := api.MergeCreateFile([]string{inputPath}, outputPath, true, conf)
	if err != nil {
		return "", fmt.Errorf("failed to clean PDF (Merge strategy): %w", err)
	}

	if err := api.ValidateFile(outputPath, conf); err != nil {
		fmt.Printf("[!] Warning: Output PDF validation issue: %v\n", err)
	}

	if err := randomizeTimestamp(outputPath); err != nil {
		fmt.Printf("Warning: Could not randomize timestamp: %v\n", err)
	}

	if pad {
        if err := padFileToStandardSize(outputPath); err != nil {
             fmt.Printf("Warning: Padding failed: %v\n", err)
        }
    }

	return outputPath, nil
}
