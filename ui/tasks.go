package ui

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFDF5")).
			Background(lipgloss.Color("#25A065")).
			Padding(0, 1).
			Bold(true)

	itemStyle = lipgloss.NewStyle().
			PaddingLeft(4).
			Foreground(lipgloss.Color("#FAFAFA"))

	selectedItemStyle = lipgloss.NewStyle().
				PaddingLeft(2).
				Foreground(lipgloss.Color("#FFD700")).
				Bold(true)

	paginationStyle = list.DefaultStyles().PaginationStyle.
			PaddingLeft(4)

	statusBarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#3C3C3C")).
			Padding(0, 1)

	completedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#04B575")).
			Strikethrough(true)
)

type task struct {
	title       string
	description string
	completed   bool
}

func (t task) Title() string       { return t.title }
func (t task) Description() string { return t.description }
func (t task) FilterValue() string { return t.title }

type TaskModel struct {
	list     list.Model
	choice   string
	quitting bool
	width    int
	height   int
}

func NewTaskModel() TaskModel {
	items := []list.Item{
		task{title: "📝 Write documentation", description: "Complete the README and API docs", completed: false},
		task{title: "🐛 Fix bug #123", description: "Resolve the memory leak issue", completed: false},
		task{title: "✨ Add new feature", description: "Implement dark mode support", completed: true},
		task{title: "🧪 Write tests", description: "Add unit tests for new features", completed: false},
		task{title: "🔧 Refactor code", description: "Clean up the authentication module", completed: true},
		task{title: "📊 Generate report", description: "Create monthly analytics report", completed: false},
		task{title: "🚀 Deploy to production", description: "Release version 2.0", completed: false},
		task{title: "👥 Code review", description: "Review pull requests from team", completed: true},
	}

	const defaultWidth = 80
	const listHeight = 20

	l := list.New(items, taskDelegate{}, defaultWidth, listHeight)
	l.Title = "📋 Task Manager"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.Styles.Title = titleStyle
	l.Styles.PaginationStyle = paginationStyle

	return TaskModel{
		list:   l,
		width:  defaultWidth,
		height: listHeight,
	}
}

type taskDelegate struct{}

func (d taskDelegate) Height() int                             { return 2 }
func (d taskDelegate) Spacing() int                            { return 1 }
func (d taskDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d taskDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	t, ok := listItem.(task)
	if !ok {
		return
	}

	var s strings.Builder
	var titleText, descText string

	if t.completed {
		titleText = completedStyle.Render("✓ " + t.title)
		descText = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262")).
			Render("    " + t.description)
	} else {
		titleText = "○ " + t.title
		descText = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#A0A0A0")).
			Render("    " + t.description)
	}

	if index == m.Index() {
		s.WriteString(selectedItemStyle.Render("▶ " + titleText))
	} else {
		s.WriteString(itemStyle.Render(titleText))
	}

	s.WriteString("\n")
	s.WriteString(descText)

	fmt.Fprint(w, s.String())
}

func (m TaskModel) Init() tea.Cmd {
	return nil
}

func (m TaskModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetWidth(msg.Width)
		m.list.SetHeight(msg.Height - 4)
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit

		case "enter":
			i, ok := m.list.SelectedItem().(task)
			if ok {
				m.choice = i.title
			}
			return m, nil

		case " ":
			// Toggle task completion
			selectedItem := m.list.SelectedItem()
			if t, ok := selectedItem.(task); ok {
				t.completed = !t.completed
				m.list.SetItem(m.list.Index(), t)
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m TaskModel) Reset() TaskModel {
	return NewTaskModel()
}

func (m TaskModel) View() string {
	if m.quitting {
		return ""
	}

	helpText := helpStyle.Render(
		"⌨  Controls: ↑/↓ navigate • space toggle • enter select • / filter • q quit",
	)

	completedCount := 0
	totalCount := m.list.Items()
	for _, item := range totalCount {
		if t, ok := item.(task); ok && t.completed {
			completedCount++
		}
	}

	statusBar := statusBarStyle.Render(
		fmt.Sprintf(" 📊 Progress: %d/%d completed ", completedCount, len(totalCount)),
	)

	return docStyle.Render(
		lipgloss.JoinVertical(
			lipgloss.Left,
			m.list.View(),
			statusBar,
			helpText,
		),
	)
}
