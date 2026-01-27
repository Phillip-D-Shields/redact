package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"redact/internal/cleaner" 
	"redact/internal/license"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/cobra"
)

var watchCmd = &cobra.Command{
	Use:   "watch [directory]",
	Short: "Monitor a folder and auto-clean new files",
	Long: `Watch mode turns a directory into a 'Magic Folder'.
Any file you drag into this folder will be automatically detected,
scrubbed, and the clean version will be saved to a '_clean' subfolder.`,
	Args: cobra.ExactArgs(1), // User must provide the folder path
	Run: func(cmd *cobra.Command, args []string) {

		// --- LICENSE CHECK START ---
		if !license.Validate() {
			fmt.Println("--------------------------------------------------")
			fmt.Println("🔒 ACCESS DENIED: Watch Mode is a Pro Feature")
			fmt.Println("--------------------------------------------------")
			fmt.Println("Lifetime Redact Pro for just $10 NZD")
			fmt.Println("To access the watch command buy a Pro key at: ")
			fmt.Println("https://redact.manifest-software.co.nz")
			fmt.Println("--------------------------------------------------")
			os.Exit(1)
		}
		// --- LICENSE CHECK END ---

		watchDir := args[0]
		cleanDir := filepath.Join(watchDir, "cleaned")

		if err := os.MkdirAll(cleanDir, 0755); err != nil {
			log.Fatalf("Error creating output directory: %v", err)
		}

		fmt.Println("-----------------------------------------")
		fmt.Printf("REDACT WATCH TOWER ACTIVE\n")
		fmt.Printf("[*] Monitoring: %s\n", watchDir)
		fmt.Printf("[*] Output:     %s\n", cleanDir)
		fmt.Println("-----------------------------------------")

		watcher, err := fsnotify.NewWatcher()
		if err != nil {
			log.Fatal(err)
		}
		defer watcher.Close()

		// listening for events
		go func() {
			for {
				select {
				case event, ok := <-watcher.Events:
					if !ok {
						return
					}
					if event.Op&fsnotify.Create == fsnotify.Create {
						
						if strings.Contains(event.Name, "cleaned") {
							continue
						}
						
						if strings.HasPrefix(filepath.Base(event.Name), ".") {
							continue
						}

						handleFileEvent(event.Name, cleanDir)
					}
				case err, ok := <-watcher.Errors:
					if !ok {
						return
					}
					log.Println("Error:", err)
				}
			}
		}()

		err = watcher.Add(watchDir)
		if err != nil {
			log.Fatal(err)
		}

		<-make(chan struct{})
	},
}

func handleFileEvent(filePath string, outputDir string) {
	time.Sleep(500 * time.Millisecond)

	fmt.Printf("[+] New file detected: %s\n", filepath.Base(filePath))

	// image clean
	_, err := cleaner.CleanImage(filePath, outputDir, false)
	if err == nil {
		fmt.Println("    -> scrubbed (Image)")
		return
	}

	// PDF Clean
	_, err = cleaner.CleanPDF(filePath, outputDir, false)
	if err == nil {
		fmt.Println("    -> scrubbed (PDF)")
		return
	}

	// video clean
	_, err = cleaner.CleanVideo(filePath, outputDir, false, false)
	if err == nil {
		fmt.Println("    -> scrubbed (Video)")
		return
	}

	fmt.Println("    -> Ignored (Unsupported type or Error)")
}

func init() {
	rootCmd.AddCommand(watchCmd)
}