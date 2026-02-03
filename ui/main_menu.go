package ui

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/moby/moby/client"
)

type menuItem struct {
	title string
	desc  string
	icon  string
}

func (m menuItem) Title() string       { return m.title }
func (m menuItem) Description() string { return m.desc }
func (m menuItem) FilterValue() string { return m.title }

type MainViewModel struct {
	currentView ViewType

	menuList list.Model

	cpuUsage    int
	memUsage    int
	diskUsage   int
	currentTime time.Time

	dockerStatus struct {
		Alive   bool
		Running int
		Stopped int
	}
	dockerError string
	taskStats   struct {
		Completed int
		Total     int
	}

	systemDashboard DashboardModel
	taskManager     TaskModel
	dockerDashboard *DockerModel
	weatherModel    WeatherModel
	whoAmIModel     WhoAmIModel

	width    int
	height   int
	quitting bool
	tick     int
}

type mainTickMsg time.Time

func NewMainViewModel() MainViewModel {
	items := []list.Item{
		menuItem{title: "System Dashboard", desc: "Real-time metrics and charts", icon: "📊"},
		menuItem{title: "Task Manager", desc: "Track and manage your tasks", icon: "📋"},
		menuItem{title: "Docker Manager", desc: "Containers, images, and services", icon: "🐳"},
		menuItem{title: "Weather", desc: "Current weather information", icon: "🌤️"},
		menuItem{title: "Who Am I", desc: "User and system information", icon: "👤"},
	}

	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Select Dashboard"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.SetShowHelp(false)

	return MainViewModel{
		currentView: MainMenuView,
		menuList:    l,
		cpuUsage:    rand.Intn(100),
		memUsage:    60 + rand.Intn(20),
		diskUsage:   65,
		currentTime: time.Now(),
		taskStats: struct {
			Completed int
			Total     int
		}{Total: 8, Completed: 3},
		systemDashboard: NewDashboardModel(),
		taskManager:     NewTaskModel(),
		dockerDashboard: nil,
		weatherModel:    NewWeatherModel(),
		whoAmIModel:     NewWhoAmIModel(),
		width:           80,
		height:          24,
	}
}

func (m MainViewModel) Init() tea.Cmd {
	return tea.Batch(
		tea.EnterAltScreen,
		m.tickCmd(),
	)
}

func (m MainViewModel) tickCmd() tea.Cmd {
	return tea.Tick(time.Millisecond*500, func(t time.Time) tea.Msg {
		return mainTickMsg(t)
	})
}

func (m MainViewModel) fetchDockerStatus() tea.Cmd {
	return func() tea.Msg {
		if os.Getenv("DOCKER_HOST") == "" {
			homeDir, err := os.UserHomeDir()
			if err == nil {
				macDockerSock := filepath.Join(homeDir, ".docker", "run", "docker.sock")
				if _, err := os.Stat(macDockerSock); err == nil {
					os.Setenv("DOCKER_HOST", "unix://"+macDockerSock)
				}
			}
		}

		cli, err := client.NewClientWithOpts(
			client.FromEnv,
			client.WithAPIVersionNegotiation(),
		)
		if err != nil {
			return DockerStatusMsg{Alive: false, Error: err}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		_, err = cli.Ping(ctx)
		if err != nil {
			return DockerStatusMsg{Alive: false, Error: err}
		}

		containers, err := cli.ContainerList(ctx, client.ContainerListOptions{All: true})
		if err != nil {
			return DockerStatusMsg{Alive: true, Running: 0, Stopped: 0}
		}

		running := 0
		stopped := 0
		for _, c := range containers {
			if c.State == "running" {
				running++
			} else {
				stopped++
			}
		}

		return DockerStatusMsg{
			Alive:   true,
			Running: running,
			Stopped: stopped,
		}
	}
}

func (m MainViewModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.menuList.SetWidth(msg.Width)
		m.menuList.SetHeight(msg.Height - 15)
		return m, nil

	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			m.quitting = true
			return m, tea.Quit
		}

		if msg.String() == "esc" && m.currentView != MainMenuView {
			m.currentView = MainMenuView
			return m, tea.Batch(m.tickCmd(), m.fetchDockerStatus())
		}

	case mainTickMsg:
		if m.currentView == MainMenuView {
			m.tick++
			m.cpuUsage = rand.Intn(100)
			m.memUsage = 60 + rand.Intn(20)
			m.currentTime = time.Time(msg)
			return m, tea.Batch(m.tickCmd(), m.fetchDockerStatus())
		}
		return m, nil

	case DockerStatusMsg:
		m.dockerStatus.Alive = msg.Alive
		if msg.Alive {
			m.dockerStatus.Running = msg.Running
			m.dockerStatus.Stopped = msg.Stopped
		}
		return m, nil
	}

	switch m.currentView {
	case MainMenuView:
		return m.updateMainMenu(msg)
	case SystemDashboardView:
		return m.updateSystemDashboard(msg)
	case TasksView:
		return m.updateTasks(msg)
	case DockerDashboardView:
		return m.updateDocker(msg)
	case WeatherView:
		return m.updateWeather(msg)
	case WhoAmIView:
		return m.updateWhoAmI(msg)
	}

	return m.forwardAllMessages(msg)
}

func (m MainViewModel) forwardMessage(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m.currentView {
	case SystemDashboardView:
		newModel, cmd := m.systemDashboard.Update(msg)
		m.systemDashboard = newModel.(DashboardModel)
		return m, cmd
	case TasksView:
		newModel, cmd := m.taskManager.Update(msg)
		m.taskManager = newModel.(TaskModel)
		return m, cmd
	case DockerDashboardView:
		if m.dockerDashboard != nil {
			newModel, cmd := m.dockerDashboard.Update(msg)
			*m.dockerDashboard = newModel.(DockerModel)
			return m, cmd
		}
	case WeatherView:
		newModel, cmd := m.weatherModel.Update(msg)
		m.weatherModel = newModel.(WeatherModel)
		return m, cmd
	case WhoAmIView:
		newModel, cmd := m.whoAmIModel.Update(msg)
		m.whoAmIModel = newModel.(WhoAmIModel)
		return m, cmd
	}
	return m, nil
}

func (m MainViewModel) forwardAllMessages(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.currentView == MainMenuView {
		return m, nil
	}

	switch m.currentView {
	case SystemDashboardView:
		newModel, cmd := m.systemDashboard.Update(msg)
		m.systemDashboard = newModel.(DashboardModel)
		return m, cmd
	case TasksView:
		newModel, cmd := m.taskManager.Update(msg)
		m.taskManager = newModel.(TaskModel)
		return m, cmd
	case DockerDashboardView:
		if m.dockerDashboard != nil {
			newModel, cmd := m.dockerDashboard.Update(msg)
			*m.dockerDashboard = newModel.(DockerModel)
			return m, cmd
		}
	case WeatherView:
		newModel, cmd := m.weatherModel.Update(msg)
		m.weatherModel = newModel.(WeatherModel)
		return m, cmd
	case WhoAmIView:
		newModel, cmd := m.whoAmIModel.Update(msg)
		m.whoAmIModel = newModel.(WhoAmIModel)
		return m, cmd
	}
	return m, nil
}

func (m MainViewModel) updateMainMenu(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter", " ":
			selectedItem := m.menuList.SelectedItem()
			if item, ok := selectedItem.(menuItem); ok {
				switch item.title {
				case "System Dashboard":
					m.systemDashboard = NewDashboardModel()
					m.currentView = SystemDashboardView
					return m, tea.Batch(m.systemDashboard.Init(), func() tea.Msg {
						return tea.WindowSizeMsg{Width: m.width, Height: m.height}
					})
				case "Task Manager":
					m.taskManager = NewTaskModel()
					m.currentView = TasksView
					return m, tea.Batch(m.taskManager.Init(), func() tea.Msg {
						return tea.WindowSizeMsg{Width: m.width, Height: m.height}
					})
				case "Docker Manager":
					if !m.dockerStatus.Alive {
						m.dockerError = "Docker is not available. Please start Docker and try again."
						return m, nil
					}
					dockerModel, err := NewDockerModel()
					if err != nil {
						m.dockerError = fmt.Sprintf("Failed to connect to Docker: %v", err)
						return m, nil
					}
					m.dockerDashboard = &dockerModel
					m.dockerError = ""
					m.currentView = DockerDashboardView
					return m, tea.Batch(m.dockerDashboard.Init(), func() tea.Msg {
						return tea.WindowSizeMsg{Width: m.width, Height: m.height}
					})
				case "Weather":
					m.weatherModel = NewWeatherModel()
					m.currentView = WeatherView
					return m, tea.Batch(m.weatherModel.Init(), func() tea.Msg {
						return tea.WindowSizeMsg{Width: m.width, Height: m.height}
					})
				case "Who Am I":
					m.whoAmIModel = NewWhoAmIModel()
					m.currentView = WhoAmIView
					return m, tea.Batch(m.whoAmIModel.Init(), func() tea.Msg {
						return tea.WindowSizeMsg{Width: m.width, Height: m.height}
					})
				}
			}
		}
	}

	var cmd tea.Cmd
	m.menuList, cmd = m.menuList.Update(msg)
	return m, cmd
}

func (m MainViewModel) updateSystemDashboard(msg tea.Msg) (tea.Model, tea.Cmd) {
	newModel, cmd := m.systemDashboard.Update(msg)
	m.systemDashboard = newModel.(DashboardModel)
	return m, cmd
}

func (m MainViewModel) updateTasks(msg tea.Msg) (tea.Model, tea.Cmd) {
	newModel, cmd := m.taskManager.Update(msg)
	m.taskManager = newModel.(TaskModel)
	return m, cmd
}

func (m MainViewModel) updateDocker(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.dockerDashboard == nil {
		return m, nil
	}
	newModel, cmd := m.dockerDashboard.Update(msg)
	*m.dockerDashboard = newModel.(DockerModel)
	return m, cmd
}

func (m MainViewModel) updateWeather(msg tea.Msg) (tea.Model, tea.Cmd) {
	newModel, cmd := m.weatherModel.Update(msg)
	m.weatherModel = newModel.(WeatherModel)
	return m, cmd
}

func (m MainViewModel) updateWhoAmI(msg tea.Msg) (tea.Model, tea.Cmd) {
	newModel, cmd := m.whoAmIModel.Update(msg)
	m.whoAmIModel = newModel.(WhoAmIModel)
	return m, cmd
}

func (m MainViewModel) View() string {
	if m.quitting {
		return ""
	}

	switch m.currentView {
	case MainMenuView:
		return m.renderMainMenu()
	case SystemDashboardView:
		return m.systemDashboard.View()
	case TasksView:
		return m.taskManager.View()
	case DockerDashboardView:
		if m.dockerDashboard != nil {
			return m.dockerDashboard.View()
		}
		return m.renderMainMenu()
	case WeatherView:
		return m.weatherModel.View()
	case WhoAmIView:
		return m.whoAmIModel.View()
	default:
		return m.renderMainMenu()
	}
}

func (m MainViewModel) renderMainMenu() string {
	var s strings.Builder

	header := mainHeaderStyle.Render("🚀 CLI-TOOL")
	s.WriteString(header + "\n\n")

	statusPanel := m.renderStatusPanel()
	s.WriteString(statusPanel + "\n\n")

	s.WriteString(m.menuList.View() + "\n\n")

	if m.dockerError != "" {
		errorBox := boxStyle.Width(m.width - 10).Render(errorStyle.Render("❌ " + m.dockerError))
		s.WriteString(errorBox + "\n\n")
	}

	help := helpStyle.Render("↑/↓: Navigate • Enter: Select • ESC: Back • q: Quit")
	s.WriteString(help)

	return docStyle.Render(s.String())
}

func (m MainViewModel) renderStatusPanel() string {
	cpuBox := m.renderMetricBox("CPU Usage", m.cpuUsage, "%", m.cpuUsage > 80)
	memBox := m.renderMetricBox("Memory", m.memUsage, "%", m.memUsage > 85)
	diskBox := m.renderMetricBox("Disk", m.diskUsage, "%", m.diskUsage > 90)
	quickStatsBox := m.renderQuickStatsBox()

	row := lipgloss.JoinHorizontal(lipgloss.Top, cpuBox, memBox, diskBox, quickStatsBox)
	return row
}

func (m MainViewModel) renderMetricBox(label string, value int, unit string, warning bool) string {
	labelText := metricLabelStyle.Render(label)

	var valueText string
	if warning {
		valueText = warningStyle.Render(fmt.Sprintf("%d%s ⚠", value, unit))
	} else {
		valueText = metricValueStyle.Render(fmt.Sprintf("%d%s", value, unit))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, labelText, "", valueText)

	if warning {
		return activeBoxStyle.Width(18).Render(content)
	}
	return boxStyle.Width(18).Render(content)
}

func (m MainViewModel) renderQuickStatsBox() string {
	var statusText string
	if m.dockerStatus.Alive {
		statusText = dockerAliveStyle.Render(fmt.Sprintf("● Docker: %d running", m.dockerStatus.Running))
	} else {
		statusText = dockerDeadStyle.Render("● Docker: Unavailable")
	}

	taskText := metricValueStyle.Render(fmt.Sprintf("📋 Tasks: %d/%d", m.taskStats.Completed, m.taskStats.Total))
	timeText := metricLabelStyle.Render(fmt.Sprintf("⏰ %s", m.currentTime.Format("15:04:05")))

	content := lipgloss.JoinVertical(lipgloss.Left, statusText, taskText, timeText)

	return boxStyle.Width(32).Render(content)
}
