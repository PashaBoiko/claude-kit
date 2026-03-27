package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

// RunConfirm shows a Y/N confirmation prompt and returns the result.
func RunConfirm(message string) (bool, error) {
	model := confirmModel{message: message}
	p := tea.NewProgram(model)
	finalModel, err := p.Run()
	if err != nil {
		return false, fmt.Errorf("failed to run confirm prompt: %w", err)
	}
	result := finalModel.(confirmModel)
	return result.confirmed, nil
}

type confirmModel struct {
	message   string
	confirmed bool
	done      bool
}

func (m confirmModel) Init() tea.Cmd {
	return nil
}

func (m confirmModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.done {
		return m, tea.Quit
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "y", "Y", "enter":
			m.confirmed = true
			m.done = true
			return m, tea.Quit
		case "n", "N", "q", "esc", "ctrl+c":
			m.confirmed = false
			m.done = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m confirmModel) View() tea.View {
	if m.done {
		if m.confirmed {
			return tea.NewView(SuccessStyle.Render("Yes") + "\n")
		}
		return tea.NewView(ErrorStyle.Render("No") + "\n")
	}
	return tea.NewView(fmt.Sprintf("%s [Y/n] ", m.message))
}
