package boards

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/eduardopaino/monday-tui/internal/model"
	"github.com/eduardopaino/monday-tui/internal/tui/styles"
)

// Item representa uma linha na lista de boards.
type Item struct {
	model model.Board
}

func (i Item) Title() string       { return i.model.Name }
func (i Item) Description() string { return i.model.Description }
func (i Item) FilterValue() string { return i.model.Name }

// Model da View de Boards.
type Model struct {
	list    list.Model
	boards  []model.Board
	loading bool
	err     error
	width   int
	height  int
}

func New(w, h int) Model {
	l := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	l.Title = " Monday.com Boards "
	l.Styles.Title = styles.TitleStyle
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)
	l.SetFilteringEnabled(true)
	l.DisableQuitKeybindings()

	return Model{
		list:    l,
		width:   w,
		height:  h,
		loading: true,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) CapturesGlobalShortcuts() bool {
	return m.list.SettingFilter()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(msg.Width, msg.Height-2)

	case LoadedBoardsMsg:
		m.loading = false
		m.err = nil
		m.boards = []model.Board(msg)
		items := make([]list.Item, len(m.boards))
		for i, b := range m.boards {
			items[i] = Item{model: b}
		}
		m.list.SetItems(items)

	case ErrorMsg:
		m.loading = false
		m.err = msg

	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if i, ok := m.list.SelectedItem().(Item); ok {
				return m, func() tea.Msg {
					return SelectBoardMsg{
						BoardID: i.model.ID,
						Name:    i.model.Name,
					}
				}
			}
		case "esc":
			if m.list.SettingFilter() || m.list.IsFiltered() {
				break
			}
			return m, nil
		case "g", "home":
			if len(m.list.Items()) > 0 {
				m.list.Select(0)
			}
			return m, nil
		case "G", "end":
			if len(m.list.Items()) > 0 {
				m.list.Select(len(m.list.Items()) - 1)
			}
			return m, nil
		}
	}

	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	if m.loading && len(m.boards) == 0 {
		return "\n  Carregando boards..."
	}
	if m.err != nil {
		return styles.ErrorStyle.Render(fmt.Sprintf("\n  Erro: %v", m.err))
	}
	return m.list.View()
}
