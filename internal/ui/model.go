package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/xishell/habitctl/internal/model"
)

// Model represents the TUI state
type Model struct {
	cursor    int
	habitList *model.HabitList
}

// NewModel creates a new TUI model
func NewModel() Model {
	return Model{
		cursor:    0,
		habitList: model.NewHabitList(),
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.habitList.Habits)-1 {
				m.cursor++
			}
		case " ":
			m.habitList.Toggle(m.cursor)
		}
	}
	return m, nil
}

// View renders the TUI
func (m Model) View() string {
	header := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#58A6FF")).
		Render("habitctl — manage your habits like services")

	var s string
	s += header + "\n\n"

	for i, habit := range m.habitList.Habits {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		checked := "[ ]"
		if habit.Done {
			checked = "[x]"
		}

		line := fmt.Sprintf("%s %s %s\n", cursor, checked, habit.Name)
		s += line
	}

	help := "\n↑/↓ move • space toggle • q quit"
	s += lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6E7681")).
		Render(help)

	return s
}
