package ui

import (
	tea "github.com/charmbracelet/bubbletea"
)

type ViewType int

const (
	MainMenuView ViewType = iota
	SystemDashboardView
	TasksView
	DockerDashboardView
	WeatherView
	WhoAmIView
)

type SwitchViewMsg struct {
	View ViewType
	Init tea.Cmd
}

type DockerStatusMsg struct {
	Alive   bool
	Error   error
	Running int
	Stopped int
}
