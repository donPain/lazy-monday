package items

import (
	"github.com/eduardopaino/monday-tui/internal/model"
)

type LoadedItemsMsg []model.Group
type ErrorMsg error
type SelectItemMsg struct {
	ItemID string
	Name   string
}
