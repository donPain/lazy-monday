package navigation

import (
	tea "github.com/charmbracelet/bubbletea"
)

// ViewType define os tipos de telas disponíveis
type ViewType int

const (
	BoardsView ViewType = iota
	ItemsView
	DetailView
)

// Navigator gerencia a troca de telas e a pilha (stack)
type Navigator struct {
	ActiveTab    ViewType
	Stack        []tea.Model
	FixedViews   map[ViewType]tea.Model
}

func NewNavigator(boards, items tea.Model) *Navigator {
	return &Navigator{
		ActiveTab: BoardsView,
		FixedViews: map[ViewType]tea.Model{
			BoardsView: boards,
			ItemsView:  items,
		},
	}
}

// Push adiciona uma tela à pilha (stack)
func (n *Navigator) Push(m tea.Model) {
	n.Stack = append(n.Stack, m)
}

// Pop remove a tela do topo da pilha
func (n *Navigator) Pop() {
	if len(n.Stack) > 0 {
		n.Stack = n.Stack[:len(n.Stack)-1]
	}
}

// Current retorna a tela que deve ser renderizada e atualizada
func (n *Navigator) Current() tea.Model {
	if len(n.Stack) > 0 {
		return n.Stack[len(n.Stack)-1]
	}
	return n.FixedViews[n.ActiveTab]
}

// SwitchTab muda a aba ativa (apenas se a stack estiver vazia)
func (n *Navigator) SwitchTab(vt ViewType) {
	if len(n.Stack) == 0 {
		n.ActiveTab = vt
	}
}

// Messages para controle de navegação
type PushMsg struct{ Model tea.Model }
type PopMsg struct{}
type SwitchTabMsg struct{ View ViewType }

func Push(m tea.Model) tea.Cmd {
	return func() tea.Msg { return PushMsg{m} }
}

func Pop() tea.Cmd {
	return func() tea.Msg { return PopMsg{} }
}

func SwitchTab(vt ViewType) tea.Cmd {
	return func() tea.Msg { return SwitchTabMsg{vt} }
}
