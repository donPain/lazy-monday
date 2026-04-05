package boards

import (
	"github.com/eduardopaino/monday-tui/internal/model"
)

type LoadedBoardsMsg []model.Board
type ErrorMsg error
type SelectBoardMsg struct {
	BoardID string
	Name    string
}
