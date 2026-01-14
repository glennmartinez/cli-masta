package ui

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type weather struct {
	Temperature float64
	Humidity    int
	Description string
	WindSpeed   float64
	Timestamp   int64
}

type WeatherModel struct {
	list     list.Model
	width    int
	height   int
	quitting bool
}

func NewWeatherModel() WeatherModel {

	const defaultWidth = 80
	const defaultHeight = 20
	//make me list of some dummy weather data
	l := list.New([]list.Item{}, list.NewDefaultDelegate(), defaultWidth, defaultHeight-5)
	l.Title = "Weather Information dudes, how is it outside?"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.SetShowHelp(false)
	l.Styles.Title = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(lipgloss.Color("#1E90FF")).
		Padding(0, 1).
		Bold(true)

	return WeatherModel{
		list:     l,
		width:    defaultWidth,
		height:   defaultHeight,
		quitting: false,
	}
}

func (m WeatherModel) Init() tea.Cmd {
	return tea.Batch(
		tea.EnterAltScreen,
	)
}

func (m WeatherModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(m.width, m.height-5)
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m WeatherModel) Reset() WeatherModel {
	return NewWeatherModel()
}

func (m WeatherModel) View() string {
	if m.quitting {
		return ""
	}
	return m.list.View()
}
