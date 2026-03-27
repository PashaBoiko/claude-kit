package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/PashaBoiko/claudekit/internal/types"
)

// RunMultiSelect shows a grouped multi-select list and returns selected items.
func RunMultiSelect(title string, items []types.RegistryItem) ([]types.RegistryItem, error) {
	choices := buildChoices(items)

	// Pre-select all items
	selected := make(map[int]bool)
	for i, choice := range choices {
		if !choice.isHeader {
			selected[i] = true
		}
	}

	model := multiSelectModel{
		choices:  choices,
		cursor:   findFirstNonHeader(choices),
		selected: selected,
	}

	p := tea.NewProgram(model)
	finalModel, err := p.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to run multi-select: %w", err)
	}

	result := finalModel.(multiSelectModel)
	if result.cancelled {
		return nil, nil
	}

	var selectedItems []types.RegistryItem
	for i, choice := range result.choices {
		if !choice.isHeader && result.selected[i] {
			selectedItems = append(selectedItems, choice.item)
		}
	}
	return selectedItems, nil
}

type itemChoice struct {
	item       types.RegistryItem
	category   string
	isHeader   bool
	headerName string
}

type multiSelectModel struct {
	choices   []itemChoice
	cursor    int
	selected  map[int]bool
	done      bool
	cancelled bool
}

func buildChoices(items []types.RegistryItem) []itemChoice {
	grouped := make(map[types.ItemType][]types.RegistryItem)
	typeOrder := []types.ItemType{types.ItemSkill, types.ItemAgent, types.ItemMCP, types.ItemCommand, types.ItemHook}

	for _, item := range items {
		grouped[item.Type] = append(grouped[item.Type], item)
	}

	typeLabels := map[types.ItemType]string{
		types.ItemSkill:   "Skills",
		types.ItemAgent:   "Agents",
		types.ItemMCP:     "MCP Servers",
		types.ItemCommand: "Commands",
		types.ItemHook:    "Hooks",
	}

	var choices []itemChoice
	for _, itemType := range typeOrder {
		groupItems, ok := grouped[itemType]
		if !ok || len(groupItems) == 0 {
			continue
		}

		choices = append(choices, itemChoice{
			isHeader:   true,
			headerName: typeLabels[itemType],
		})

		for _, item := range groupItems {
			choices = append(choices, itemChoice{
				item:     item,
				category: string(itemType),
			})
		}
	}
	return choices
}

func findFirstNonHeader(choices []itemChoice) int {
	for i, choice := range choices {
		if !choice.isHeader {
			return i
		}
	}
	return 0
}

func (m multiSelectModel) Init() tea.Cmd {
	return nil
}

func (m multiSelectModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.cancelled = true
			m.done = true
			return m, tea.Quit
		case "enter":
			m.done = true
			return m, tea.Quit
		case "up", "k":
			m.cursor = m.moveCursor(-1)
		case "down", "j":
			m.cursor = m.moveCursor(1)
		case " ":
			if !m.choices[m.cursor].isHeader {
				m.selected[m.cursor] = !m.selected[m.cursor]
			}
		case "a":
			m.selectAll(true)
		case "n":
			m.selectAll(false)
		}
	}
	return m, nil
}

func (m *multiSelectModel) moveCursor(delta int) int {
	newPos := m.cursor + delta
	for newPos >= 0 && newPos < len(m.choices) {
		if !m.choices[newPos].isHeader {
			return newPos
		}
		newPos += delta
	}
	return m.cursor
}

func (m *multiSelectModel) selectAll(value bool) {
	for i, choice := range m.choices {
		if !choice.isHeader {
			m.selected[i] = value
		}
	}
}

func (m multiSelectModel) View() tea.View {
	if m.done {
		if m.cancelled {
			return tea.NewView(ErrorStyle.Render("Cancelled.") + "\n")
		}
		count := 0
		for i, choice := range m.choices {
			if !choice.isHeader && m.selected[i] {
				count++
			}
		}
		return tea.NewView(SuccessStyle.Render(fmt.Sprintf("Selected %d items.", count)) + "\n")
	}

	var b strings.Builder
	b.WriteString(TitleStyle.Render("Select items to install:"))
	b.WriteString("\n")
	b.WriteString(DescriptionStyle.Render("space: toggle  a: all  n: none  enter: confirm  q: cancel"))
	b.WriteString("\n\n")

	for i, choice := range m.choices {
		if choice.isHeader {
			b.WriteString(SectionStyle.Render("  " + choice.headerName))
			b.WriteString("\n")
			continue
		}

		cursor := "  "
		if m.cursor == i {
			cursor = Cursor + " "
		}

		checkbox := EmptyMark
		if m.selected[i] {
			checkbox = CheckMark
		}

		name := choice.item.Name
		desc := DescriptionStyle.Render(choice.item.Description)

		b.WriteString(fmt.Sprintf("%s %s %s %s\n", cursor, checkbox, name, desc))
	}

	return tea.NewView(b.String())
}
