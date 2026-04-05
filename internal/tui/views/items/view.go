package items

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/eduardopaino/monday-tui/internal/api"
	"github.com/eduardopaino/monday-tui/internal/db"
	"github.com/eduardopaino/monday-tui/internal/model"
	"github.com/eduardopaino/monday-tui/internal/tui/navigation"
	"github.com/eduardopaino/monday-tui/internal/tui/styles"
)

type Item struct {
	model     model.Item
	groupName string
	color     string
	tracked   string
}

type timeEntryForm struct {
	active        bool
	itemID        string
	itemName      string
	inputs        []textinput.Model
	focus         int
	entries       []model.TimeEntry
	selectedEntry int
	message       string
	err           string
}

func truncate(value string, width int) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}
	runes := []rune(value)
	if len(runes) <= width {
		return value
	}
	if width <= 1 {
		return string(runes[:width])
	}
	return string(runes[:width-1]) + "…"
}

func (i Item) Title() string {
	kind := "•"
	if i.model.HasSubitems() {
		kind = "▶"
	}

	tracked := i.tracked
	if strings.TrimSpace(tracked) == "" {
		tracked = i.model.TrackedTime()
	}

	return fmt.Sprintf(
		"%s %-42s %-14s %-8s %-10s",
		kind,
		truncate(i.model.Name, 42),
		truncate(i.model.Status(), 14),
		truncate(tracked, 8),
		truncate(i.model.Estimate(), 10),
	)
}

func (i Item) Description() string {
	return fmt.Sprintf(
		"group=%s  tags=%s  owner=%s",
		truncate(i.groupName, 18),
		truncate(i.model.Tags(), 22),
		truncate(i.model.Assignees(), 24),
	)
}

func (i Item) FilterValue() string {
	return strings.Join([]string{
		i.model.Name,
		i.groupName,
		i.model.Status(),
		i.model.Assignees(),
		i.model.Tags(),
	}, " ")
}

type Model struct {
	list       list.Model
	items      []model.Item
	groups     []model.Group
	loading    bool
	err        error
	width      int
	height     int
	boardID    string
	database   *db.DB
	apiClient  *api.Client
	timeTotals map[string]string
	timeForm   timeEntryForm
}

func New(w, h int, database *db.DB, apiClient *api.Client) Model {
	l := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	l.Title = " Assigned Board Items "
	l.Styles.Title = styles.TitleStyle
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)
	l.SetFilteringEnabled(true)
	l.DisableQuitKeybindings()

	return Model{
		list:       l,
		width:      w,
		height:     h,
		loading:    false,
		database:   database,
		apiClient:  apiClient,
		timeTotals: map[string]string{},
	}
}

func newTimeEntryInputs(now time.Time) []textinput.Model {
	day := textinput.New()
	day.Placeholder = "03"
	day.SetValue(fmt.Sprintf("%02d", now.Day()))
	day.Prompt = "Dia: "
	day.CharLimit = 2
	day.Width = 8
	day.Focus()

	start := textinput.New()
	start.Placeholder = "09:00"
	start.Prompt = "Início: "
	start.CharLimit = 5
	start.Width = 10

	end := textinput.New()
	end.Placeholder = "10:30"
	end.Prompt = "Fim: "
	end.CharLimit = 5
	end.Width = 10

	return []textinput.Model{day, start, end}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) CapturesGlobalShortcuts() bool {
	return m.timeForm.active || m.list.SettingFilter()
}

func (m *Model) applyInputFocus() {
	for idx := range m.timeForm.inputs {
		if idx == m.timeForm.focus {
			m.timeForm.inputs[idx].Focus()
			continue
		}
		m.timeForm.inputs[idx].Blur()
	}
}

func (m *Model) loadTimeEntries(itemID string) {
	if m.database == nil {
		m.timeForm.entries = nil
		return
	}
	entries, err := m.database.GetTimeEntries(itemID)
	if err != nil {
		m.timeForm.err = err.Error()
		return
	}
	m.timeForm.entries = entries
	if m.timeForm.selectedEntry >= len(entries) {
		m.timeForm.selectedEntry = max(0, len(entries)-1)
	}
}

func (m *Model) refreshTimeTotals() {
	m.timeTotals = map[string]string{}
	if m.database == nil {
		return
	}
	for _, g := range m.groups {
		for _, item := range g.Items {
			total, err := m.database.GetTimeEntryTotalMinutes(item.ID)
			if err == nil && total > 0 {
				m.timeTotals[item.ID] = model.FormatMinutes(total)
			}
		}
	}
}

func (m *Model) rebuildList() {
	var rendered []list.Item
	var rawItems []model.Item
	for _, g := range m.groups {
		for _, item := range g.Items {
			rawItems = append(rawItems, item)
			tracked := item.TrackedTime()
			if local, ok := m.timeTotals[item.ID]; ok && strings.TrimSpace(local) != "" {
				tracked = local
			}
			rendered = append(rendered, Item{
				model:     item,
				groupName: g.Title,
				color:     g.Color,
				tracked:   tracked,
			})
		}
	}
	m.items = rawItems
	m.list.Title = fmt.Sprintf(" Assigned Items [%d] ", len(rendered))
	_ = m.list.SetItems(rendered)
}

func (m *Model) openTimeEntryForm(selected Item) {
	m.timeForm = timeEntryForm{
		active:   true,
		itemID:   selected.model.ID,
		itemName: selected.model.Name,
		inputs:   newTimeEntryInputs(time.Now()),
	}
	m.applyInputFocus()
	m.loadTimeEntries(selected.model.ID)
}

func (m *Model) saveCurrentTimeEntry() tea.Cmd {
	dayValue, err := strconv.Atoi(strings.TrimSpace(m.timeForm.inputs[0].Value()))
	if err != nil {
		m.timeForm.err = "dia inválido"
		m.timeForm.message = ""
		return nil
	}

	entry, err := model.NewTimeEntry(
		m.timeForm.itemID,
		dayValue,
		m.timeForm.inputs[1].Value(),
		m.timeForm.inputs[2].Value(),
		time.Now(),
	)
	if err != nil {
		m.timeForm.err = err.Error()
		m.timeForm.message = ""
		return nil
	}

	if m.database == nil {
		m.timeForm.err = "banco local não disponível"
		return nil
	}
	if err := m.database.SaveTimeEntry(&entry); err != nil {
		m.timeForm.err = err.Error()
		m.timeForm.message = ""
		return nil
	}

	m.timeForm.err = ""
	m.timeForm.message = fmt.Sprintf("Apontamento salvo localmente: %s", entry.DurationText())
	m.refreshTimeTotals()
	m.rebuildList()

	if m.apiClient != nil {
		result, err := m.apiClient.SyncTimeTrackingDelta(m.timeForm.itemID, entry.DurationMinutes*60)
		if err != nil {
			_ = m.database.UpdateTimeEntrySyncStatus(entry.ID, false, err.Error())
			m.timeForm.message = fmt.Sprintf("Salvo localmente, mas o Monday não atualizou: %v", err)
		} else {
			_ = m.database.UpdateTimeEntrySyncStatus(entry.ID, true, "")
			m.timeTotals[m.timeForm.itemID] = model.FormatMinutes(result.TotalSeconds / 60)
			m.rebuildList()
			m.timeForm.message = fmt.Sprintf("Salvo no Monday: %d segundos (%.2fh)", result.TotalSeconds, result.TotalHours())
		}
	}

	m.loadTimeEntries(m.timeForm.itemID)
	return nil
}

func (m *Model) deleteSelectedTimeEntry() tea.Cmd {
	if len(m.timeForm.entries) == 0 || m.database == nil {
		return nil
	}

	entry := m.timeForm.entries[m.timeForm.selectedEntry]
	if err := m.database.DeleteTimeEntry(entry.ID); err != nil {
		m.timeForm.err = err.Error()
		m.timeForm.message = ""
		return nil
	}

	m.timeForm.err = ""
	m.timeForm.message = fmt.Sprintf("Apontamento removido localmente: %s", entry.SummaryText())
	m.refreshTimeTotals()
	m.rebuildList()

	if m.apiClient != nil && entry.SyncedToMonday {
		result, err := m.apiClient.SyncTimeTrackingDelta(m.timeForm.itemID, -(entry.DurationMinutes * 60))
		if err != nil {
			m.timeForm.message = fmt.Sprintf("Removido localmente, mas o Monday não atualizou: %v", err)
		} else {
			m.timeTotals[m.timeForm.itemID] = model.FormatMinutes(result.TotalSeconds / 60)
			m.rebuildList()
			m.timeForm.message = fmt.Sprintf("Removido e sincronizado no Monday: %d segundos (%.2fh)", result.TotalSeconds, result.TotalHours())
		}
	}

	m.loadTimeEntries(m.timeForm.itemID)
	return nil
}

func (m Model) updateTimeForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.timeForm.active = false
		m.timeForm.err = ""
		m.timeForm.message = ""
		return m, nil
	case "tab":
		m.timeForm.focus = (m.timeForm.focus + 1) % len(m.timeForm.inputs)
		m.applyInputFocus()
		return m, nil
	case "shift+tab":
		m.timeForm.focus--
		if m.timeForm.focus < 0 {
			m.timeForm.focus = len(m.timeForm.inputs) - 1
		}
		m.applyInputFocus()
		return m, nil
	case "enter":
		return m, m.saveCurrentTimeEntry()
	case "j", "down":
		if len(m.timeForm.entries) > 0 && m.timeForm.selectedEntry < len(m.timeForm.entries)-1 {
			m.timeForm.selectedEntry++
		}
		return m, nil
	case "k", "up":
		if len(m.timeForm.entries) > 0 && m.timeForm.selectedEntry > 0 {
			m.timeForm.selectedEntry--
		}
		return m, nil
	case "d":
		return m, m.deleteSelectedTimeEntry()
	}

	if len(m.timeForm.inputs) == 0 {
		return m, nil
	}

	var cmd tea.Cmd
	m.timeForm.inputs[m.timeForm.focus], cmd = m.timeForm.inputs[m.timeForm.focus].Update(msg)
	return m, cmd
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(msg.Width, msg.Height-3)

	case LoadedItemsMsg:
		m.loading = false
		m.err = nil
		m.groups = []model.Group(msg)
		m.refreshTimeTotals()
		m.rebuildList()

	case ErrorMsg:
		m.loading = false
		m.err = msg

	case tea.KeyMsg:
		if m.timeForm.active {
			return m.updateTimeForm(msg)
		}

		switch msg.String() {
		case "enter":
			if i, ok := m.list.SelectedItem().(Item); ok {
				return m, func() tea.Msg {
					return SelectItemMsg{ItemID: i.model.ID, Name: i.model.Name}
				}
			}
		case "p", "P":
			if i, ok := m.list.SelectedItem().(Item); ok {
				m.openTimeEntryForm(i)
				return m, nil
			}
		case "esc":
			if m.list.SettingFilter() || m.list.IsFiltered() {
				break
			}
			return m, navigation.Pop()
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

func (m Model) timeFormView() string {
	if !m.timeForm.active {
		return ""
	}

	inputLine := lipgloss.JoinHorizontal(
		lipgloss.Left,
		m.timeForm.inputs[0].View(),
		"  ",
		m.timeForm.inputs[1].View(),
		"  ",
		m.timeForm.inputs[2].View(),
	)

	entries := []string{"Nenhum apontamento local ainda."}
	if len(m.timeForm.entries) > 0 {
		entries = make([]string, 0, len(m.timeForm.entries))
		for idx, entry := range m.timeForm.entries {
			prefix := "  "
			if idx == m.timeForm.selectedEntry {
				prefix = "➜ "
			}
			status := "⚠ local"
			if entry.SyncedToMonday {
				status = "✅ Monday"
			}
			line := fmt.Sprintf("%s%s %s", prefix, status, entry.SummaryText())
			if entry.SyncError != "" {
				line += fmt.Sprintf(" — %s", truncate(entry.SyncError, 48))
			}
			entries = append(entries, line)
		}
	}

	feedback := ""
	if m.timeForm.err != "" {
		feedback = styles.ErrorStyle.Render(m.timeForm.err)
	} else if m.timeForm.message != "" {
		feedback = lipgloss.NewStyle().Foreground(styles.K9sGreen).Render(m.timeForm.message)
	}

	body := lipgloss.JoinVertical(
		lipgloss.Left,
		lipgloss.NewStyle().Bold(true).Foreground(styles.K9sOrange).Render("Apontamento manual de horas"),
		fmt.Sprintf("Item: %s", m.timeForm.itemName),
		"Digite o dia do mês, hora inicial e hora final.",
		inputLine,
		lipgloss.NewStyle().Foreground(styles.K9sGrey).Render(" enter salvar • tab trocar campo • j/k navegar logs • d apagar • esc fechar "),
		feedback,
		lipgloss.JoinVertical(lipgloss.Left, entries...),
	)

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.K9sOrange).
		Padding(0, 1).
		Width(max(60, m.width-4)).
		Render(body)
}

func (m Model) View() string {
	if m.loading {
		return "\n  Carregando itens atribuídos..."
	}
	if m.err != nil {
		return styles.ErrorStyle.Render(fmt.Sprintf("\n  Erro: %v", m.err))
	}
	if len(m.list.Items()) == 0 {
		return "\n  Nenhum item atribuído encontrado neste quadro."
	}

	help := lipgloss.NewStyle().Foreground(styles.K9sGrey).Render(" j/k move • g/G top/bottom • / search • p apontar horas • enter select ")
	columns := lipgloss.NewStyle().Foreground(styles.K9sCyan).Bold(true).Render(" TIPO NOME                                       STATUS         TEMPO    EST.      ")

	parts := []string{help, columns, m.list.View()}
	if m.timeForm.active {
		parts = append(parts, m.timeFormView())
	}
	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
