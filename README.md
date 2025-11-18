# CLI Tool with Cobra and Bubble Tea

A beautiful, interactive command-line tool built with [Cobra](https://github.com/spf13/cobra) for CLI framework and [Bubble Tea](https://github.com/charmbracelet/bubbletea) for stunning terminal UIs.

## Features

✨ **Beautiful Terminal UI** - Rich, interactive interfaces powered by Bubble Tea
📋 **Task Manager** - Manage tasks with an elegant list interface
📊 **Live Dashboard** - Real-time system metrics with animated visualizations
🎨 **Styled Components** - Beautiful colors and layouts using Lipgloss
⌨️ **Keyboard Navigation** - Intuitive controls for all interactions

## Installation

### Prerequisites

- Go 1.21 or higher

### Build from Source

```bash
# Clone the repository
cd cli-tool

# Install dependencies
go mod download

# Build the binary
go build -o cli-tool .

# Run the tool
./cli-tool
```

## Usage

### Help Command

Display all available commands:

```bash
./cli-tool --help
```

### Task Manager

Launch the interactive task manager:

```bash
./cli-tool tasks
```

**Task Manager Controls:**
- `↑/↓` or `j/k` - Navigate through tasks
- `Space` - Toggle task completion
- `Enter` - Select a task
- `/` - Filter tasks
- `q` or `Ctrl+C` - Quit

**Features:**
- ✅ Mark tasks as complete/incomplete
- 🔍 Search and filter tasks
- 📊 Progress tracking
- 🎨 Beautiful visual indicators

### Dashboard

Launch the live system dashboard:

```bash
./cli-tool dashboard
```

**Dashboard Features:**
- 📈 Real-time CPU usage monitoring
- 💾 Memory usage statistics
- 💿 Disk usage metrics
- 🌐 Network activity (requests, connections)
- ⏱️ System uptime
- 📊 Animated bar charts
- ⚠️ Warning indicators for high resource usage
- 🔄 Auto-refresh every 500ms

**Dashboard Controls:**
- `q`, `ESC`, or `Ctrl+C` - Quit

## Project Structure

```
cli-tool/
├── main.go           # Application entry point
├── cmd/              # Cobra commands
│   ├── root.go       # Root command definition
│   ├── tasks.go      # Task manager command
│   └── dashboard.go  # Dashboard command
├── ui/               # Bubble Tea UI components
│   ├── tasks.go      # Task manager UI model
│   └── dashboard.go  # Dashboard UI model
├── go.mod            # Go module definition
└── README.md         # This file
```

## Technologies Used

- **[Cobra](https://github.com/spf13/cobra)** - A powerful CLI framework for Go
- **[Bubble Tea](https://github.com/charmbracelet/bubbletea)** - A Go framework for building terminal UIs
- **[Lipgloss](https://github.com/charmbracelet/lipgloss)** - Style definitions for terminal rendering
- **[Bubbles](https://github.com/charmbracelet/bubbles)** - Common Bubble Tea components

## Screenshots

### Task Manager
- Interactive list with checkboxes
- Completion tracking
- Search/filter functionality
- Color-coded completed tasks

### Dashboard
- Multiple metric boxes showing system stats
- Animated bar charts for CPU and memory
- Blinking status indicators
- Warning alerts for high resource usage

## Customization

### Adding New Commands

1. Create a new file in the `cmd/` directory
2. Define your command using Cobra
3. Add it to the root command in `init()`

Example:
```go
var myCmd = &cobra.Command{
    Use:   "mycommand",
    Short: "Description",
    Run: func(cmd *cobra.Command, args []string) {
        // Your logic here
    },
}

func init() {
    rootCmd.AddCommand(myCmd)
}
```

### Creating New UI Components

1. Create a new file in the `ui/` directory
2. Implement the Bubble Tea `Model` interface:
   - `Init() tea.Cmd`
   - `Update(tea.Msg) (tea.Model, tea.Cmd)`
   - `View() string`

## Contributing

Feel free to extend this tool with:
- New commands
- Additional UI components
- Enhanced visualizations
- More interactive features

## License

MIT License - Feel free to use and modify as needed!

## Learn More

- [Cobra Documentation](https://github.com/spf13/cobra)
- [Bubble Tea Tutorial](https://github.com/charmbracelet/bubbletea/tree/master/tutorials)
- [Lipgloss Examples](https://github.com/charmbracelet/lipgloss#examples)