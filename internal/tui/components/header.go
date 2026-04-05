package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/eduardopaino/monday-tui/internal/tui/styles"
)

type Header struct {
	BoardName string
	Account   string
	Context   string
	Width     int
}

func (h Header) View() string {
	boardName := h.BoardName
	if strings.TrimSpace(boardName) == "" {
		boardName = "Select a board"
	}

	userName := h.Account
	if strings.TrimSpace(userName) == "" {
		userName = "Loading..."
	}

	left := lipgloss.JoinVertical(
		lipgloss.Left,
		fmt.Sprintf("%s %s", styles.InfoKeyStyle.Render("Context:"), styles.InfoValStyle.Render(h.Context)),
		fmt.Sprintf("%s %s", styles.InfoKeyStyle.Render("Board:  "), styles.InfoValStyle.Render(boardName)),
		fmt.Sprintf("%s %s", styles.InfoKeyStyle.Render("User:   "), styles.InfoValStyle.Render(userName)),
		fmt.Sprintf("%s %s", styles.InfoKeyStyle.Render("Scope:  "), styles.InfoValStyle.Render("Assigned to me")),
	)

	shortcuts := lipgloss.JoinVertical(
		lipgloss.Left,
		fmt.Sprintf("%s Help        %s Search", styles.InfoKeyStyle.Render("<?>"), styles.InfoKeyStyle.Render("</>")),
		fmt.Sprintf("%s Open        %s Top/Bottom", styles.InfoKeyStyle.Render("<enter>"), styles.InfoKeyStyle.Render("<g/G>")),
		fmt.Sprintf("%s Boards      %s Quit", styles.InfoKeyStyle.Render("<1/2>"), styles.InfoKeyStyle.Render("<q>")),
	)

	logo := styles.LogoStyle.Render(strings.Join([]string{
		"LAZY",
		"MONDAY",
		"Monday.com TUI",
	}, "\n"))

	columns := lipgloss.JoinHorizontal(
		lipgloss.Top,
		lipgloss.NewStyle().Width(max(28, h.Width/3)).Render(left),
		lipgloss.NewStyle().Width(max(28, h.Width/3)).Render(shortcuts),
		lipgloss.NewStyle().Render(logo),
	)

	border := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(styles.K9sGrey)

	return border.Width(h.Width).Render(columns)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
