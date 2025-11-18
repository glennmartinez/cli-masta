package cmd

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/glennmartin/cli-tool/ui"
	"github.com/spf13/cobra"
)

var weatherCmd = &cobra.Command{
	Use:   "weather",
	Short: "Interactive Weather Dashboard",
	Long:  `Launch an interactive dashboard to view current weather information for a specified city.`,
	Run: func(cmd *cobra.Command, args []string) {
		model := ui.NewWeatherModel()

		p := tea.NewProgram(model, tea.WithAltScreen())

		if _, err := p.Run(); err != nil {
			fmt.Printf("Error running weather dashboard: %v\n", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(weatherCmd)
}
