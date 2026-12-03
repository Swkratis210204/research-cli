package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "research",
	Short: "A personal research assistant CLI",
	Long: `research is a CLI tool for fetching, summarizing and organizing academic papers.

Docs & issues: https://github.com/Swkratis210204/research-cli`,
}

// Execute is called by main.go to start the CLI
func Execute() {
	// cobra already prints the error to stderr
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// init hides the completion command from the help menu
func init() {
	rootCmd.SetHelpCommand(&cobra.Command{Hidden: true})
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}
