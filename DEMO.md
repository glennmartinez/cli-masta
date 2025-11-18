# CLI Tool Demo Guide

Welcome! This guide will walk you through the features of this CLI tool.

## 🚀 Quick Start

After building the project, you have access to two main interactive commands:

### 1. Task Manager

Run the interactive task manager:

```bash
./cli-tool tasks
```

or with Make:

```bash
make tasks
```

#### What You'll See:

```
╭─────────────────────────────────────────────────────────╮
│  📋 Task Manager                                        │
╰─────────────────────────────────────────────────────────╯

  ▶ ○ 📝 Write documentation
      Complete the README and API docs

    ○ 🐛 Fix bug #123
      Resolve the memory leak issue

    ✓ ✨ Add new feature
      Implement dark mode support

    ○ 🧪 Write tests
      Add unit tests for new features

    ✓ 🔧 Refactor code
      Clean up the authentication module
```

#### Interactive Features:

- **Navigate**: Use arrow keys (↑/↓) or vim keys (j/k)
- **Toggle**: Press `Space` to mark tasks complete/incomplete
- **Search**: Press `/` to filter tasks
- **Select**: Press `Enter` to select a task
- **Quit**: Press `q` or `Ctrl+C`

#### Visual Indicators:

- ○ = Incomplete task
- ✓ = Completed task (shown in green with strikethrough)
- ▶ = Currently selected item
- Progress bar shows completion status at the bottom

---

### 2. Live Dashboard

Run the real-time dashboard:

```bash
./cli-tool dashboard
```

or with Make:

```bash
make dashboard
```

#### What You'll See:

```
╭──────────────────────────────────────────────────────╮
│  🚀 SYSTEM DASHBOARD                                 │
╰──────────────────────────────────────────────────────╯

╭──────────────╮  ╭──────────────╮  ╭──────────────╮
│  CPU Usage   │  │   Memory     │  │    Disk      │
│              │  │              │  │              │
│    45%       │  │    68%       │  │    65%       │
╰──────────────╯  ╰──────────────╯  ╰──────────────╯

╭──────────────╮  ╭──────────────╮  ╭──────────────╮
│   Uptime     │  │  Requests    │  │ Active Conn  │
│              │  │              │  │              │
│    3 hrs     │  │    1247      │  │     42       │
╰──────────────╯  ╰──────────────╯  ╰──────────────╯

╭────────────────────────────────────────────────────╮
│  CPU Activity                                      │
│  ████████████████████░░░░░░░░░░░░░░░░░░░░░░  45%  │
╰────────────────────────────────────────────────────╯

╭────────────────────────────────────────────────────╮
│  Memory Activity                                   │
│  ██████████████████████████████░░░░░░░░░░░░░  68%  │
╰────────────────────────────────────────────────────╯

╭────────────────────────────────────────────────────╮
│  System Status                                     │
│                                                    │
│  ● API Service: Online                            │
│  ● Database: Connected                            │
╰────────────────────────────────────────────────────╯
```

#### Dashboard Features:

- **Auto-refresh**: Updates every 500ms
- **Color-coded metrics**: 
  - Green = Normal (< 60%)
  - Yellow = Warning (60-80%)
  - Red = Critical (> 80%)
- **Animated indicators**: Status dots blink to show live updates
- **Warning alerts**: Automatically appear when resources are high
- **Bar charts**: Visual representation of CPU and memory usage

#### Controls:

- **Quit**: Press `q`, `ESC`, or `Ctrl+C`

---

## 🎨 Visual Features

### Color Scheme

This tool uses a beautiful color palette:

- **Primary**: Purple (`#7D56F4`)
- **Success**: Green (`#04B575`)
- **Warning**: Orange (`#FF8C00`)
- **Accent**: Gold (`#FFD700`)
- **Info**: Cyan (`#00D9FF`)

### Styling

- **Rounded borders** for a modern look
- **Double borders** for highlighted/warning elements
- **Bold text** for important information
- **Strikethrough** for completed items
- **Color gradients** in progress bars

---

## 📋 Command Reference

### Help

```bash
./cli-tool --help
```

Shows all available commands and options.

### Tasks

```bash
./cli-tool tasks
```

Launch the interactive task manager.

### Dashboard

```bash
./cli-tool dashboard
```

Launch the live monitoring dashboard.

### Version

```bash
./cli-tool --version
```

Display version information.

---

## 🛠️ Make Commands

For convenience, use these Make targets:

```bash
make help        # Show all available commands
make build       # Build the binary
make run         # Run the help command
make tasks       # Run task manager
make dashboard   # Run dashboard
make install     # Install dependencies
make clean       # Clean build artifacts
make install-bin # Install to $GOPATH/bin
```

---

## 💡 Tips & Tricks

### Task Manager

1. **Bulk operations**: Navigate and toggle multiple tasks quickly with space
2. **Find tasks fast**: Use the `/` filter to search by keywords
3. **Track progress**: Watch the progress bar update as you complete tasks

### Dashboard

1. **Watch trends**: Observe how metrics change over time
2. **Spot issues**: Red bars and warning symbols indicate problems
3. **Monitor continuously**: Let it run in a separate terminal window

---

## 🎯 Use Cases

### Development Workflow

Keep the dashboard open while developing to monitor:
- CPU usage during builds
- Memory consumption during tests
- System health during intensive operations

### Task Management

Use the task manager to:
- Track daily todos
- Manage sprint tasks
- Checklist for deployment steps
- Code review checklist

---

## 🔧 Customization Ideas

Want to extend this tool? Here are some ideas:

1. **Add more commands**: Create new Cobra commands in `cmd/`
2. **Custom tasks**: Load tasks from a JSON/YAML file
3. **Real metrics**: Connect to actual system APIs for true monitoring
4. **Persistence**: Save task state to a database
5. **Themes**: Add different color schemes
6. **More charts**: Add pie charts, line graphs, sparklines
7. **Notifications**: Desktop alerts for critical metrics

---

## 📚 Learn More

This project demonstrates:

- **Cobra** for command-line interface structure
- **Bubble Tea** for terminal user interfaces
- **Lipgloss** for beautiful styling
- **Bubbles** for reusable UI components

Check the README.md for links to documentation and tutorials!

---

Enjoy your beautiful CLI tool! 🎉