package cmd

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/glennmartin/cli-tool/ui"
	"github.com/spf13/cobra"
)

var scrolltestCmd = &cobra.Command{
	Use:   "scrolltest",
	Short: "Test scrollable viewport with dummy data",
	Long:  `A simple test view to demonstrate proper viewport scrolling with 50 dummy items.`,
	Run: func(cmd *cobra.Command, args []string) {
		model := ui.NewScrollTestModel()
		p := tea.NewProgram(model, tea.WithAltScreen())

		if _, err := p.Run(); err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(scrolltestCmd)
}
