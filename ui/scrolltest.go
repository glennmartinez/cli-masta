package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type ScrollTestModel struct {
	viewport viewport.Model
	ready    bool
}

func NewScrollTestModel() ScrollTestModel {
	return ScrollTestModel{
		ready: false,
	}
}

func (m ScrollTestModel) Init() tea.Cmd {
	return tea.EnterAltScreen
}

func (m ScrollTestModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if !m.ready {
			// Initialize viewport with fixed dimensions
			m.viewport = viewport.New(78, 15) // 78 chars wide, 15 lines tall
			m.viewport.YPosition = 0

			// Enable scrollbar styling
			m.viewport.Style = lipgloss.NewStyle().
				BorderStyle(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("62")).
				PaddingRight(2)

			// Generate dummy data - 50 items
			var content strings.Builder
			for i := 1; i <= 50; i++ {
				content.WriteString(fmt.Sprintf("Item %02d: This is a scrollable item with some data\n", i))
			}

			m.viewport.SetContent(content.String())
			m.ready = true
		}
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		}
	}

	// Update viewport (handles arrow keys, page up/down, etc.)
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m ScrollTestModel) View() string {
	if !m.ready {
		return "Initializing..."
	}

	var s strings.Builder

	// Header
	header := headerStyle.Render("📜 SCROLL TEST")
	s.WriteString(header + "\n\n")

	// Info
	info := helpStyle.Render(fmt.Sprintf(
		"Viewing %d-%d of 50 items | %.0f%%",
		m.viewport.YOffset+1,
		min(m.viewport.YOffset+m.viewport.Height, 50),
		m.viewport.ScrollPercent()*100,
	))
	s.WriteString(info + "\n\n")

	// Create scrollbar
	scrollbar := m.renderScrollbar()

	// Combine viewport content and scrollbar (content LEFT, scrollbar RIGHT)
	content := lipgloss.JoinHorizontal(
		lipgloss.Top,
		lipgloss.NewStyle().Width(78).Render(m.viewport.View()),
		lipgloss.NewStyle().Width(2).Align(lipgloss.Right).Render(scrollbar),
	)

	// Scrollable box with border (no internal padding to match viewport height)
	scrollBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#874BFD")).
		Width(84).
		Height(17).
		Render(content)
	s.WriteString(scrollBox + "\n\n")

	// Help
	help := helpStyle.Render("↑/↓: Scroll • PgUp/PgDn: Page • q: Quit")
	s.WriteString(help)

	return docStyle.Render(s.String())
}

func (m ScrollTestModel) renderScrollbar() string {
	totalLines := 50
	visibleLines := m.viewport.Height

	// Box adds 2 lines for border (top + bottom), so scrollbar needs to be taller
	boxHeight := 15 // Match content area inside the box

	if totalLines <= visibleLines {
		// No scrollbar needed, return empty space matching height
		var empty strings.Builder
		for i := 0; i < boxHeight; i++ {
			empty.WriteString(" ")
			if i < boxHeight-1 {
				empty.WriteString("\n")
			}
		}
		return empty.String()
	}

	// Calculate scrollbar position
	scrollbarHeight := boxHeight
	thumbHeight := max(1, (visibleLines*scrollbarHeight)/totalLines)
	thumbPosition := (m.viewport.YOffset * (scrollbarHeight - thumbHeight)) / max(1, (totalLines-visibleLines))

	var scrollbar strings.Builder
	trackStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("238"))
	thumbStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("105"))

	for i := 0; i < scrollbarHeight; i++ {
		if i >= thumbPosition && i < thumbPosition+thumbHeight {
			scrollbar.WriteString(thumbStyle.Render("█"))
		} else {
			scrollbar.WriteString(trackStyle.Render("░"))
		}
		if i < scrollbarHeight-1 {
			scrollbar.WriteString("\n")
		}
	}

	return scrollbar.String()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
