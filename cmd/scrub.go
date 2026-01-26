package cmd

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
	"path/filepath"

	"redact/internal/cleaner"

	"github.com/spf13/cobra"
)

// Variables to store flag values
var inputFile string
var outputDir string
var pad bool
var nuke bool

// scrubCmd represents the scrub command
var scrubCmd = &cobra.Command{
	Use:   "scrub",
	Short: "Clean a specific file or directory",
	Long: `Scrub analyzes the provided file, identifies its type,
and removes EXIF data, author tags, and hidden metadata.`,
	Run: func(cmd *cobra.Command, args []string) {
		start := time.Now()
		fmt.Println("-----------------------------------------")
		fmt.Println("REDACT PROTOCOL INITIATED")
		fmt.Println("-----------------------------------------")

		if inputFile == "" {
			fmt.Println("Error: No input file provided. Use -i to specify a file.")
			return
		}

		fmt.Printf("[*] Target File: %s\n", inputFile)

		if _, err := os.Stat(inputFile); os.IsNotExist(err) {
			fmt.Printf("Error: File %s does not exist\n", inputFile)
			return
		}

		fileType, err := detectFileType(inputFile)
		if err != nil {
			fmt.Printf("Error detecting file type: %v\n", err)
			return
		}

		fmt.Printf("[*] Detected Type: %s\n", fileType)

		var cleanPath string

		switch fileType {
		case "image/jpeg", "image/png", "image/gif":
			fmt.Println("[*] Routing to Image Scrubber...")
			cleanPath, err = cleaner.CleanImage(inputFile, outputDir, pad)

		case "application/pdf":
			fmt.Println("[*] Routing to PDF Scrubber...")
			cleanPath, err = cleaner.CleanPDF(inputFile, outputDir, pad)

		case "video/mp4", "video/quicktime", "video/x-msvideo", "video/x-matroska":
			fmt.Println("[*] Routing to Video Scrubber...")
			cleanPath, err = cleaner.CleanVideo(inputFile, outputDir, pad, nuke)


		default:
			fmt.Printf("[!] Error: Unsupported file type '%s'.\n", fileType)
			fmt.Println("    Only JPG, PNG, PDF and common video formats are currently supported.")
			return
		}

		if err != nil {
			fmt.Printf("[!] Error processing file: %v\n", err)
			return
		}

		duration := time.Since(start)
		fmt.Printf("[*] Success! File cleaned in %v\n", duration)
		fmt.Printf("[*] Clean File: %s\n", cleanPath)
	},
}

// detect file type by reading the first 512 bytes
func detectFileType(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	// Read first 512 bytes
	buffer := make([]byte, 512)
	_, err = f.Read(buffer)
	if err != nil {
		return "", err
	}

	// Use standard library to detect content type
	contentType := http.DetectContentType(buffer)
	mimeType := strings.Split(contentType, ";")[0]

    // --- FIX STARTS HERE ---
    // If Go can't figure it out, check the file extension
    if mimeType == "application/octet-stream" {
        ext := strings.ToLower(filepath.Ext(path))
        switch ext {
        case ".mov", ".qt":
            return "video/quicktime", nil
        case ".mkv":
            return "video/x-matroska", nil
        case ".avi":
            return "video/x-msvideo", nil
        case ".mp4", ".m4v":
            return "video/mp4", nil
        }
    }


    return mimeType, nil
}

func init() {
	rootCmd.AddCommand(scrubCmd)

	// flags
	scrubCmd.Flags().StringVarP(&inputFile, "input", "i", "", "Path to the input file (required)")
	scrubCmd.Flags().StringVarP(&outputDir, "output", "o", "", "Directory to save the cleaned file")
	scrubCmd.Flags().BoolVarP(&pad, "pad", "p", false, "Pad file size to obfuscate it from ISP analysis")
	scrubCmd.Flags().BoolVar(&nuke, "nuke", false, "Aggressively scrub video metadata using exiftool")

	// mark input as required
	scrubCmd.MarkFlagRequired("input")
}
