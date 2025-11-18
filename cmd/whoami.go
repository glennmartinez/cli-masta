package cmd

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/glennmartin/cli-tool/ui"

	"github.com/spf13/cobra"
)

var whoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: "Display current user and system information",
	Long:  `Shows information about the current user, hostname, and current date/time in an interactive terminal UI.`,
	Run: func(cmd *cobra.Command, args []string) {
		model := ui.NewWhoAmIModel()
		p := tea.NewProgram(model, tea.WithAltScreen())

		if _, err := p.Run(); err != nil {
			fmt.Printf("Error running whoami: %v\n", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(whoamiCmd)
}
