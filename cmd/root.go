package cmd

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/glennmartin/cli-tool/config"
	"github.com/glennmartin/cli-tool/ui"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "cli-tool",
	Short: "A beautiful CLI tool built with Cobra and Bubble Tea",
	Long: `A feature-rich command-line tool that demonstrates the power of Cobra and Bubble Tea.
This tool provides an interactive task manager with a beautiful terminal UI.`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		// Initialize config on every command
		if err := config.Init(); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to initialize config: %v\n", err)
		}
	},
	Run: func(cmd *cobra.Command, args []string) {
		p := tea.NewProgram(ui.NewMainViewModel(), tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
			os.Exit(1)
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolP("version", "v", false, "Print version information")

	// Add config command
	rootCmd.AddCommand(configCmd)
}

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Show configuration information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(config.GetConfigInfo())

		cfg, err := config.LoadConfig()
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			return
		}

		fmt.Printf("\nCurrent Configuration:\n")
		fmt.Printf("  Theme: %s\n", cfg.App.Theme)
		fmt.Printf("  Log Level: %s\n", cfg.App.LogLevel)
		fmt.Printf("  Auto Update: %v\n", cfg.App.AutoUpdate)
		fmt.Printf("\nEnabled Plugins:\n")
		for name, plugin := range cfg.Plugins {
			if plugin.Enabled {
				fmt.Printf("  ✓ %s\n", name)
			}
		}
	},
}
