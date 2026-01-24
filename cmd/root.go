package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "redact",
	Short: "A privacy-first metadata scrubber",
	Long: `Redact is a local-first tool for sanitizing files.
It strips metadata from Images, PDFs, and Office documents
to protect your anonymity.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {}