package cleaner

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func generateSafeFilename(outputDir, extension string) string {
	bytes := make([]byte, 4) // 4 bytes = 8 hex characters
	if _, err := rand.Read(bytes); err != nil {
		return filepath.Join(outputDir, "safe_file"+extension)
	}
	randomID := hex.EncodeToString(bytes)
	return filepath.Join(outputDir, "safe_"+randomID+extension)
}

func randomizeTimestamp(path string) error {

	// set it to a fixed "neutral" date to avoid
	// logic errors. This is often safer for anonymity (everyone looks the same).
	neutralDate := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)

	return os.Chtimes(path, neutralDate, neutralDate)
}


func padFileToStandardSize(path string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return err
	}

	currentSize := info.Size()

	// Define standard buckets (in bytes)
	// 1MB, 5MB, 10MB, 25MB, 50MB...
	buckets := []int64{
		1 * 1024 * 1024,
		5 * 1024 * 1024,
		10 * 1024 * 1024,
		25 * 1024 * 1024,
	}

	var targetSize int64
	for _, b := range buckets {
		if currentSize < b {
			targetSize = b
			break
		}
	}

	// file is bigger than our biggest bucket, do nothing
	if targetSize == 0 {
		return nil
	}

	paddingNeeded := targetSize - currentSize

	junk := make([]byte, paddingNeeded)
	_, err = rand.Read(junk) 
	if err != nil {
		return err
	}

	_, err = f.Write(junk)
	return err
}

func commandExists(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}
