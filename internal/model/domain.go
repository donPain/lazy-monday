package model

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Account representa as configurações e metadados da conta Monday.com.
type Account struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Slug              string `json:"slug"`
	FirstDayOfWeek    string `json:"first_day_of_week"`
	ShowHolidays      bool   `json:"show_holidays"`
	SignUpProductKind string `json:"sign_up_product_kind"`
	CountryCode       string `json:"country_code"`
	Plan              Plan   `json:"plan"`
}

// User representa o usuário autenticado pela API token.
type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
	Title string `json:"title,omitempty"`
	URL   string `json:"url,omitempty"`
}

// Plan detalha o plano de assinatura da conta.
type Plan struct {
	Tier     string `json:"tier"`
	MaxUsers int    `json:"max_users"`
	Period   string `json:"period"`
}

// BoardColumn representa uma coluna configurada em um board.
type BoardColumn struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Type  string `json:"type"`
}

// Board representa um quadro no Monday.com.
type Board struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	BoardKind   string  `json:"board_kind"`
	Groups      []Group `json:"groups,omitempty"`
}

// Group representa um grupo dentro de um Board.
type Group struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Color string `json:"color"`
	Items []Item `json:"items,omitempty"`
}

// Item representa uma tarefa ou linha dentro de um grupo.
type Item struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	CreatedAt    string        `json:"created_at"`
	UpdatedAt    string        `json:"updated_at"`
	ColumnValues []ColumnValue `json:"column_values,omitempty"`
	Subitems     []Item        `json:"subitems,omitempty"`
}

// ColumnValue representa o valor de uma coluna específica de um item.
type ColumnValue struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	Value string `json:"value"`
	Type  string `json:"type"`
}

// TimeEntry representa um apontamento manual local associado a um item.
type TimeEntry struct {
	ID              int64  `json:"id"`
	ItemID          string `json:"item_id"`
	EntryDate       string `json:"entry_date"`
	StartTime       string `json:"start_time"`
	EndTime         string `json:"end_time"`
	DurationMinutes int    `json:"duration_minutes"`
	CreatedAt       string `json:"created_at,omitempty"`
	SyncedToMonday  bool   `json:"synced_to_monday,omitempty"`
	SyncError       string `json:"sync_error,omitempty"`
}

// TimeTrackingInfo representa o estado atual da coluna nativa de time tracking no Monday.
type TimeTrackingInfo struct {
	ItemID          string `json:"item_id"`
	BoardID         string `json:"board_id"`
	ColumnID        string `json:"column_id"`
	DurationSeconds int    `json:"duration_seconds"`
	Running         bool   `json:"running"`
}

// TimeTrackingUpdateResult descreve o total confirmado após uma sincronização com o Monday.
type TimeTrackingUpdateResult struct {
	ItemID       string `json:"item_id"`
	BoardID      string `json:"board_id"`
	ColumnID     string `json:"column_id"`
	TotalSeconds int    `json:"total_seconds"`
}

func (r TimeTrackingUpdateResult) TotalHours() float64 {
	return float64(r.TotalSeconds) / 3600
}

func NewTimeEntry(itemID string, day int, startTime, endTime string, now time.Time) (TimeEntry, error) {
	if day < 1 || day > 31 {
		return TimeEntry{}, fmt.Errorf("dia inválido: use um valor entre 1 e 31")
	}

	date := time.Date(now.Year(), now.Month(), day, 0, 0, 0, 0, now.Location())
	if date.Month() != now.Month() || date.Day() != day {
		return TimeEntry{}, fmt.Errorf("dia %02d não existe em %s", day, now.Month())
	}

	startParsed, err := time.ParseInLocation("15:04", strings.TrimSpace(startTime), now.Location())
	if err != nil {
		return TimeEntry{}, fmt.Errorf("hora inicial inválida, use HH:MM")
	}
	endParsed, err := time.ParseInLocation("15:04", strings.TrimSpace(endTime), now.Location())
	if err != nil {
		return TimeEntry{}, fmt.Errorf("hora final inválida, use HH:MM")
	}

	startAt := time.Date(date.Year(), date.Month(), date.Day(), startParsed.Hour(), startParsed.Minute(), 0, 0, now.Location())
	endAt := time.Date(date.Year(), date.Month(), date.Day(), endParsed.Hour(), endParsed.Minute(), 0, 0, now.Location())
	if !endAt.After(startAt) {
		return TimeEntry{}, fmt.Errorf("a hora final deve ser maior que a hora inicial")
	}

	duration := int(endAt.Sub(startAt).Minutes())
	return TimeEntry{
		ItemID:          itemID,
		EntryDate:       date.Format("2006-01-02"),
		StartTime:       startAt.Format("15:04"),
		EndTime:         endAt.Format("15:04"),
		DurationMinutes: duration,
	}, nil
}

func FormatMinutes(minutes int) string {
	if minutes <= 0 {
		return "00h00"
	}
	hours := minutes / 60
	rest := minutes % 60
	return fmt.Sprintf("%02dh%02d", hours, rest)
}

func (t TimeEntry) DurationText() string {
	return FormatMinutes(t.DurationMinutes)
}

func (t TimeEntry) SummaryText() string {
	return fmt.Sprintf("%s %s-%s (%s)", t.EntryDate, t.StartTime, t.EndTime, t.DurationText())
}

func (i Item) columnText(match func(ColumnValue) bool) string {
	for _, cv := range i.ColumnValues {
		if match(cv) && strings.TrimSpace(cv.Text) != "" {
			return cv.Text
		}
	}
	return ""
}

func (i Item) ColumnTextByID(columnIDs ...string) string {
	wanted := map[string]struct{}{}
	for _, id := range columnIDs {
		wanted[strings.ToLower(id)] = struct{}{}
	}
	return i.columnText(func(cv ColumnValue) bool {
		_, ok := wanted[strings.ToLower(cv.ID)]
		return ok
	})
}

func (i Item) ColumnTextByType(columnTypes ...string) string {
	wanted := map[string]struct{}{}
	for _, t := range columnTypes {
		wanted[strings.ToLower(t)] = struct{}{}
	}
	return i.columnText(func(cv ColumnValue) bool {
		_, ok := wanted[strings.ToLower(cv.Type)]
		return ok
	})
}

func (i Item) Status() string {
	if status := i.ColumnTextByType("status"); status != "" {
		return status
	}
	return "No Status"
}

func (i Item) Assignees() string {
	for _, cv := range i.ColumnValues {
		colType := strings.ToLower(cv.Type)
		colID := strings.ToLower(cv.ID)
		if colType == "people" || strings.Contains(colType, "person") || strings.Contains(colID, "people") || strings.Contains(colID, "person") {
			if strings.TrimSpace(cv.Text) != "" {
				return cv.Text
			}
			return "Unassigned"
		}
	}
	return "Unassigned"
}

func (i Item) Tags() string {
	if tags := i.ColumnTextByType("tags"); tags != "" {
		return tags
	}
	return "-"
}

func (i Item) TrackedTime() string {
	if tracked := i.ColumnTextByType("time_tracking"); tracked != "" {
		return tracked
	}
	return "00:00"
}

func (i Item) Estimate() string {
	for _, cv := range i.ColumnValues {
		colID := strings.ToLower(cv.ID)
		colType := strings.ToLower(cv.Type)
		if strings.Contains(colID, "est") || strings.Contains(colID, "estim") || colType == "numbers" {
			if strings.TrimSpace(cv.Text) != "" {
				return cv.Text
			}
		}
	}
	return "-"
}

func (i Item) HasSubitems() bool {
	return len(i.Subitems) > 0
}

func (i Item) PeopleIDs() []string {
	for _, cv := range i.ColumnValues {
		colType := strings.ToLower(cv.Type)
		colID := strings.ToLower(cv.ID)
		if !(colType == "people" || strings.Contains(colType, "person") || strings.Contains(colID, "people") || strings.Contains(colID, "person")) {
			continue
		}

		var payload struct {
			PersonsAndTeams []struct {
				ID any `json:"id"`
			} `json:"personsAndTeams"`
		}
		if err := json.Unmarshal([]byte(cv.Value), &payload); err != nil {
			continue
		}

		ids := make([]string, 0, len(payload.PersonsAndTeams))
		for _, entity := range payload.PersonsAndTeams {
			ids = append(ids, fmt.Sprintf("%v", entity.ID))
		}
		return ids
	}
	return nil
}
