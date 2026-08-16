package tui

import (
	"errors"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textarea"

	tea "charm.land/bubbletea/v2"
)

var ErrCanceled = errors.New("memo input canceled")

func InputMemoBody() (string, error) {

	initial := newMemoInputModel()

	program := tea.NewProgram(initial)

	result, err := program.Run()
	if err != nil {
		return "", fmt.Errorf("could not run program: %w", err)
	}

	model, ok := result.(memoInputModel)
	if !ok {
		return "", fmt.Errorf("unexpected result type %T", result)
	}

	if model.canceled {
		return "", ErrCanceled
	}

	body := model.textarea.Value()

	if strings.TrimSpace(body) == "" {
		return "", errors.New("memo body cannot be empty")
	}
	return body, nil

}

// 　Modelの構造体
type memoInputModel struct {
	textarea      textarea.Model
	canceled      bool
	err           error
	VirtualCursor bool
}

// Modelの初期化処理
// testarea何に仮想カーソルを表示せず
// ターミナルのカーソルを使用する
func newMemoInputModel() memoInputModel {
	ta := textarea.New()

	ta.Placeholder = "Enter a memo body..."
	ta.Focus()
	ta.SetWidth(80)
	ta.SetHeight(10)

	vc := memoInputModel{}
	vc.VirtualCursor = true

	return memoInputModel{
		textarea: ta,
	}
}

func (m memoInputModel) Init() tea.Cmd {
	return textarea.Blink
}

func (m memoInputModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.canceled = true
			return m, tea.Quit
		case "ctrl+shift+s":
			return m, tea.Quit
		}
	}

	m.textarea, cmd = m.textarea.Update(msg)
	return m, cmd
}

func (m memoInputModel) View() tea.View {
	s := "\n\nctrl+shift+s: save / esc: cancel"
	return tea.NewView(m.textarea.View() + s)
}
