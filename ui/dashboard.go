package ui

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tickMsg time.Time

var (
	// chartBarStyle = lipgloss.NewStyle().
	// 		Foreground(lipgloss.Color("#00D9FF"))

	warningStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FF8C00")).
		Bold(true)
)

type DashboardModel struct {
	width       int
	height      int
	cpuUsage    int
	memUsage    int
	diskUsage   int
	uptime      int
	requests    int
	activeConn  int
	quitting    bool
	tick        int
	welcomeMsg  string
	currentTime time.Time
}

func NewDashboardModel() DashboardModel {
	return DashboardModel{
		width:       80,
		height:      24,
		cpuUsage:    rand.Intn(100),
		memUsage:    rand.Intn(100),
		diskUsage:   65,
		uptime:      12345,
		requests:    1247,
		activeConn:  42,
		tick:        0,
		currentTime: time.Now(),
	}
}

func (m DashboardModel) Init() tea.Cmd {
	return tickCmd()
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Millisecond*500, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m DashboardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		}

	case tickMsg:
		m.tick++
		// Simulate changing metrics
		m.cpuUsage = rand.Intn(100)
		m.memUsage = 60 + rand.Intn(20)
		m.requests += rand.Intn(10)
		m.activeConn = 30 + rand.Intn(30)
		m.uptime++
		m.currentTime = time.Now()
		return m, tickCmd()
	}

	return m, nil
}

func (m DashboardModel) Reset() DashboardModel {
	return NewDashboardModel()
}

func (m DashboardModel) View() string {
	if m.quitting {
		return ""
	}

	var s strings.Builder

	// Header
	header := headerStyle.Render("🚀 SYSTEM DASHBOARD")
	s.WriteString(header + "\n\n")

	// Row 1: System Metrics
	cpuBox := m.renderMetricBox("CPU Usage", m.cpuUsage, "%", m.cpuUsage > 80)
	memBox := m.renderMetricBox("Memory", m.memUsage, "%", m.memUsage > 85)
	diskBox := m.renderMetricBox("Disk", m.diskUsage, "%", m.diskUsage > 90)
	wlcmsg := m.renderStringBox("Welcome", m.welcomeMsg, "Hello", false)

	row1 := lipgloss.JoinHorizontal(lipgloss.Top, cpuBox, memBox, diskBox, wlcmsg)
	s.WriteString(row1 + "\n")

	// Row 2: Network Metrics
	uptimeBox := m.renderMetricBox("Uptime", m.uptime/3600, "hrs", false)
	reqBox := m.renderMetricBox("Requests", m.requests, "", false)
	connBox := m.renderMetricBox("Active Conn", m.activeConn, "", false)
	datetimeBox := m.renderDateTimeBox()

	row2 := lipgloss.JoinHorizontal(lipgloss.Top, uptimeBox, reqBox, connBox, datetimeBox)
	s.WriteString(row2 + "\n")

	// CPU Usage Chart
	cpuChart := m.renderBarChart("CPU Activity", m.cpuUsage)
	s.WriteString(cpuChart + "\n")

	// Memory Chart
	memChart := m.renderBarChart("Memory Activity w", m.memUsage)
	s.WriteString(memChart + "\n")

	// Status Indicators
	status := m.renderStatusIndicators()
	s.WriteString(status + "\n")

	// Help text
	helpText := helpStyle.Render("Press 'q' or 'ESC' to quit • Updates every 500ms")
	s.WriteString("\n" + helpText)

	return docStyle.Render(s.String())
}

func (m DashboardModel) renderMetricBox(label string, value int, unit string, warning bool) string {
	labelText := metricLabelStyle.Render(label)

	var valueText string
	if warning {
		valueText = warningStyle.Render(fmt.Sprintf("%d%s ⚠", value, unit))
	} else {
		valueText = metricValueStyle.Render(fmt.Sprintf("%d%s", value, unit))
	}

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		labelText,
		"",
		valueText,
	)

	if warning {
		return activeBoxStyle.Width(18).Render(content)
	}
	return boxStyle.Width(18).Render(content)
}

func (m DashboardModel) renderStringBox(label string, value string, unit string, warning bool) string {
	labelText := metricLabelStyle.Render(label)

	var valueText string
	if warning {
		valueText = warningStyle.Render(fmt.Sprintf("%s %s ⚠", value, unit))
	} else {
		valueText = metricValueStyle.Render(fmt.Sprintf("%s %s", value, unit))
	}

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		labelText,
		"",
		valueText,
	)

	if warning {
		return activeBoxStyle.Width(28).Render(content)
	}
	return boxStyle.Width(28).Render(content)
}

func (m DashboardModel) renderDateTimeBox() string {
	date := m.currentTime.Format("2006-01-02")
	timeStr := m.currentTime.Format("15:04:05")

	labelText := metricLabelStyle.Render("Date & Time")
	dateTimeText := metricValueStyle.Render(fmt.Sprintf("%s %s", date, timeStr))

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		labelText,
		"",
		dateTimeText,
	)

	return boxStyle.Width(28).Render(content)
}

func (m DashboardModel) renderBarChart(title string, percentage int) string {
	const maxBars = 50
	filledBars := int(float64(percentage) / 100.0 * float64(maxBars))

	bar := strings.Repeat("█", filledBars)
	empty := strings.Repeat("░", maxBars-filledBars)

	var barColor lipgloss.Style
	if percentage > 80 {
		barColor = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6B6B"))
	} else if percentage > 60 {
		barColor = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFD93D"))
	} else {
		barColor = lipgloss.NewStyle().Foreground(lipgloss.Color("#6BCF7F"))
	}

	chartContent := fmt.Sprintf("%s\n%s%s %3d%%",
		metricLabelStyle.Render(title),
		barColor.Render(bar),
		lipgloss.NewStyle().Foreground(lipgloss.Color("#3C3C3C")).Render(empty),
		percentage,
	)

	return boxStyle.Width(60).Render(chartContent)
}

func (m DashboardModel) renderStatusIndicators() string {
	indicators := []string{}

	// Service status
	if m.tick%4 < 2 {
		indicators = append(indicators, successStyle.Render("● API Service: Online"))
	} else {
		indicators = append(indicators, successStyle.Render("◉ API Service: Online"))
	}

	if m.tick%3 == 0 {
		indicators = append(indicators, successStyle.Render("● Database: Connected"))
	} else {
		indicators = append(indicators, successStyle.Render("◉ Database: Connected"))
	}

	if m.cpuUsage > 80 {
		indicators = append(indicators, warningStyle.Render("⚠ High CPU Usage Detected"))
	}

	if m.memUsage > 85 {
		indicators = append(indicators, warningStyle.Render("⚠ High Memory Usage"))
	}

	statusContent := strings.Join(indicators, "\n")
	return boxStyle.Width(60).Render(
		metricLabelStyle.Render("System Status\n\n") + statusContent,
	)
}
