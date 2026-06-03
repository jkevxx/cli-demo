package cmd

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
)

// Track local flags
var taskPriority string

func init() {
	// Register the command to the root hierarchy
	rootCmd.AddCommand(addCmd)

	// Add a local string flag (Name, shorthand, default value, description)
	addCmd.Flags().StringVarP(&taskPriority, "priority", "p", "low", "Priority tier of the task")
}

var addCmd = &cobra.Command{
	Use:   "add [task name]",
	Short: "Add a new task to the queue",
	// Validate arguments before execution
	Args: cobra.ExactArgs(1),
	// Use RunE to natively bubble up Go errors to the terminal
	RunE: func(cmd *cobra.Command, args []string) error {
		taskName := args[0]

		if taskName == "" {
			return errors.New("task name cannot be empty")
		}

		fmt.Printf("Successfully added task: '%s' with [%s] priority!\n", taskName, taskPriority)
		return nil
	},
}
