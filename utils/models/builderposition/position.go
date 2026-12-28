package builderposition

import (
	"fmt"
	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/utils/models/parserposition"
)

type Position struct {
	Board          board.Board
	ActiveColor    board.SideColor
	Castling       [4]bool
	EnPassant      *board.Square
	HalfmoveClock  uint8
	FullmoveNumber uint16
}

func (p Position) MakeMoveWithCopy(move board.Move) (Position, error) {
	p.updateHalfmoveClock(move)
	p.updateFullMoveNumber()
	p.updateEnPassant(move)

	if err := p.Board.MakeMove(move); err != nil {
		return Position{}, fmt.Errorf("MakeMove: %w", err)
	}

	p.updateCastlingRights(move)

	if err := p.swapActiveColor(); err != nil {
		return Position{}, fmt.Errorf("MakeMove: %w", err)
	}

	return p, nil
}

func (p *Position) MakeMove(move board.Move) error {
	p.updateHalfmoveClock(move)
	p.updateFullMoveNumber()
	p.updateEnPassant(move)

	if err := p.Board.MakeMove(move); err != nil {
		return fmt.Errorf("MakeMove: %w", err)
	}

	p.updateCastlingRights(move)

	if err := p.swapActiveColor(); err != nil {
		return fmt.Errorf("MakeMove: %w", err)
	}

	return nil
}

func (p *Position) updateCastlingRights(move board.Move) {
	if move.From == board.A1 || move.To == board.A1 {
		p.Castling[parserposition.WhiteQueenside] = false
	}

	if move.From == board.H1 || move.To == board.H1 {
		p.Castling[parserposition.WhiteKingside] = false
	}

	if move.From == board.A8 || move.To == board.A8 {
		p.Castling[parserposition.BlackQueenside] = false
	}

	if move.From == board.H8 || move.To == board.H8 {
		p.Castling[parserposition.BlackKingside] = false
	}

	if move.From == board.E1 {
		p.Castling[parserposition.WhiteKingside] = false
		p.Castling[parserposition.WhiteQueenside] = false
	}

	if move.From == board.E8 {
		p.Castling[parserposition.BlackKingside] = false
		p.Castling[parserposition.BlackQueenside] = false
	}
}

func (p *Position) swapActiveColor() error {
	newColor, err := board.GetReversedColor(p.ActiveColor)
	if err != nil {
		return fmt.Errorf("swapActiveColor: %w", err)
	}
	p.ActiveColor = newColor
	return nil
}

func (p *Position) updateEnPassant(move board.Move) {
	p.EnPassant = nil

	piece, _ := p.Board.PieceAt(move.From)
	if piece != board.Pawn {
		return
	}

	if move.To == move.From+8*2 {
		temp := board.Square(move.From + 8)
		p.EnPassant = &temp
	}

	if move.To == move.From-8*2 {
		temp := board.Square(move.From - 8)
		p.EnPassant = &temp
	}
}

func (p *Position) updateFullMoveNumber() {
	if p.ActiveColor == board.Black {
		p.FullmoveNumber++
	}
}

func (p *Position) updateHalfmoveClock(move board.Move) {
	if toPiece, _ := p.Board.PieceAt(move.To); toPiece != board.NoPiece {
		p.HalfmoveClock = 0
		return
	}

	if piece, _ := p.Board.PieceAt(move.From); piece == board.Pawn {
		p.HalfmoveClock = 0
		return
	}
	p.HalfmoveClock++
}
