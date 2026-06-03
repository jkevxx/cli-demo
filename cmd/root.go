package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Define the base application command
var rootCmd = &cobra.Command{
	Use:   "cli-demo",
	Short: "cli-demo is a basic CLI tool for project tasks",
	Long:  `A highly efficient command-line application built in Go using Cobra to automate workflows.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
