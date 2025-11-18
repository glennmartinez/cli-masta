package cmd

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/glennmartin/cli-tool/ui"
	"github.com/spf13/cobra"
)

var tasksCmd = &cobra.Command{
	Use:   "tasks",
	Short: "Launch the interactive task manager",
	Long:  `Start the beautiful Bubble Tea TUI for managing your tasks interactively.`,
	Run: func(cmd *cobra.Command, args []string) {
		p := tea.NewProgram(ui.NewTaskModel(), tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(tasksCmd)
}
