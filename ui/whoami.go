package ui

import (
	"fmt"
	"os"
	"os/user"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type WhoAmIModel struct {
	username    string
	hostname    string
	homeDir     string
	currentTime time.Time
	width       int
	height      int
	quitting    bool
}

func NewWhoAmIModel() WhoAmIModel {
	currentUser, err := user.Current()
	username := "unknown"
	homeDir := "unknown"
	if err == nil {
		username = currentUser.Username
		homeDir = currentUser.HomeDir
	}

	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	return WhoAmIModel{
		username:    username,
		hostname:    hostname,
		homeDir:     homeDir,
		currentTime: time.Now(),
		width:       80,
		height:      24,
		quitting:    false,
	}
}

type timeTickMsg time.Time

func (m WhoAmIModel) Init() tea.Cmd {
	return tea.Batch(
		tea.EnterAltScreen,
		timeTickCmd(),
	)
}

// Command that sends a tick message every second
func timeTickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return timeTickMsg(t)
	})
}

func (m WhoAmIModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		// Terminal was resized
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		// Handle keyboard input
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		}

	case timeTickMsg:
		// Update the current time
		m.currentTime = time.Time(msg)
		// Schedule the next tick
		return m, timeTickCmd()
	}

	return m, nil
}

func (m WhoAmIModel) Reset() WhoAmIModel {
	return NewWhoAmIModel()
}

func (m WhoAmIModel) View() string {
	if m.quitting {
		return successStyle.Render("Goodbye! 👋\n")
	}

	var s strings.Builder

	// Header
	header := headerStyle.Render("👤 WHO AM I")
	s.WriteString(header + "\n\n")

	// User Info Box
	userInfo := m.renderInfoBox("User Information", []InfoItem{
		{"Username", m.username},
		{"Hostname", m.hostname},
		{"Home Directory", m.homeDir},
	})

	// Date/Time Box
	dateTimeInfo := m.renderInfoBox("Current Date & Time", []InfoItem{
		{"Date", m.currentTime.Format("Monday, January 2, 2006")},
		{"Time", m.currentTime.Format("3:04:05 PM")},
		{"Timezone", m.currentTime.Format("MST")},
	})

	// Arrange boxes side by side
	row := lipgloss.JoinHorizontal(lipgloss.Top, userInfo, dateTimeInfo)
	s.WriteString(row + "\n")

	// Help text
	help := helpStyle.Render("Press 'q', 'ESC', or 'Ctrl+C' to quit")
	s.WriteString("\n" + help)

	return docStyle.Render(s.String())
}

// Helper type for displaying key-value pairs
type InfoItem struct {
	Label string
	Value string
}

// Renders a box with labeled information
func (m WhoAmIModel) renderInfoBox(title string, items []InfoItem) string {
	var content strings.Builder

	// Title
	content.WriteString(metricLabelStyle.Render(title) + "\n\n")

	// Items
	for _, item := range items {
		label := metricLabelStyle.Render(item.Label + ":")
		value := metricValueStyle.Render(item.Value)
		content.WriteString(fmt.Sprintf("%-20s %s\n", label, value))
	}

	return boxStyle.Width(40).Render(content.String())
}
