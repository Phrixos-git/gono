package tui

import (
	memopkg "Gono/internal/memo"
	"fmt"
	"os"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// TUI用の描画設定
var baseStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("240"))

// 　Modelの構造体
type memoListTable struct {
	table table.Model
}

func (m memoListTable) Init() tea.Cmd {
	return nil
}

func (m memoListTable) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			if m.table.Focused() {
				m.table.Blur()
			} else {
				m.table.Focus()
			}
		case "q", "ctrl+c":
			return m, tea.Quit
		case "enter":
			return m, tea.Sequence(
				tea.Printf("ID: %s", m.table.SelectedRow()[0]),
				tea.Printf("Title: %s", m.table.SelectedRow()[1]),
				tea.Printf("Date: %s", m.table.SelectedRow()[2]),
			)
		}
	}
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m memoListTable) View() tea.View {
	return tea.NewView(baseStyle.Render(m.table.View()) + "\n" + m.table.HelpView() + "\n")
}

func ListMemoShow(memos []memopkg.Memo) {
	columns := []table.Column{
		{Title: "ID", Width: 2},
		{Title: "Title", Width: 16},
		{Title: "UpdateTime", Width: 18},
	}

	rows := make([]table.Row, 0, len(memos))
	for _, memo := range memos {
		rows = append(rows, table.Row{
			memo.ID,
			memo.Title,
			memo.UpdatedAt,
		})
	}
	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(10),
		table.WithWidth(42),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("#b16286")).
		BorderBottom(true).
		Bold(false)
	t.SetStyles(s)

	m := memoListTable{t}
	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Println("ERROR running Show", err)
		os.Exit(1)
	}
}
