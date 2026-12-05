package position

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/uci/input/parser"
)

type Position struct {
	Board          board.Board
	ActiveColor    board.SideColor
	Castling       parser.CastlingRights
	EnPassant      *board.Square
	HalfmoveClock  uint8
	FullmoveNumber uint16
}

func (p *Position) MakeMove(move board.Move) error {
	if err := p.Board.MakeMove(move); err != nil {
		return fmt.Errorf("MakeMove: %w", err)
	}

	newColor, err := board.GetReversedColor(p.ActiveColor)
	if err != nil {
		return fmt.Errorf("MakeMove: %w", err)
	}
	p.ActiveColor = newColor

	return nil
}
