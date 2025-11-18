package cmd

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/glennmartin/cli-tool/ui"
	"github.com/spf13/cobra"
)

var dockerCmd = &cobra.Command{
	Use:   "docker",
	Short: "Interactive Docker dashboard",
	Long:  `Launch an interactive dashboard to manage Docker containers and images. View, start, stop, and delete containers and images.`,
	Run: func(cmd *cobra.Command, args []string) {
		model, err := ui.NewDockerModel()
		if err != nil {
			fmt.Printf("❌ Error connecting to Docker:\n%v\n\n", err)
			fmt.Println("🔧 Troubleshooting:")
			fmt.Println("  1. Make sure Docker Desktop is running")
			fmt.Println("  2. Check Docker is accessible: docker ps")
			fmt.Println("  3. On macOS, Docker Desktop must be started first")
			fmt.Println("  4. Try: open -a Docker")
			return
		}

		p := tea.NewProgram(model, tea.WithAltScreen())

		if _, err := p.Run(); err != nil {
			fmt.Printf("Error running docker dashboard: %v\n", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(dockerCmd)
}
