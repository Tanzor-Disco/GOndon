package board

import (
	"fmt"
)

const (
	whiteKingsideRookSquare  = H1
	whiteQueensideRookSquare = A1

	blackKingsideRookSquare  = H8
	blackQueensideRookSquare = A8

	whiteKingsideAfterCastleRookSquare  = F1
	whiteQueensideAfterCastleRookSquare = D1

	blackKingsideAfterCastleRookSquare  = F8
	blackQueensideAfterCastleRookSquare = D8
)

type Board struct {
	Sides [2]Side
}

func NewBoard() (Board, error) {

	white, err := NewSide(White)
	if err != nil {
		return Board{}, fmt.Errorf("NewBoard: %w", err)
	}
	black, err := NewSide(Black)
	if err != nil {
		return Board{}, fmt.Errorf("NewBoard: %w", err)
	}

	return Board{
		Sides: [2]Side{white, black},
	}, nil
}

func (b *Board) PieceAt(square Square) (PieceType, SideColor, bool) {
	if !IsValidSquare(square) {
		return NoPiece, NoColor, false
	}

	pieceType, ok := b.Sides[Black].PieceAt(square)
	if ok {
		return pieceType, Black, true
	}

	pieceType, ok = b.Sides[White].PieceAt(square)
	if ok {
		return pieceType, White, true
	}

	return NoPiece, NoColor, false
}

func (b *Board) AddPiece(square Square, piece PieceType, color SideColor) error {
	if !IsValidSquare(square) {
		return fmt.Errorf("AddPiece: invalid square")
	}
	if !IsValidPieceType(piece) {
		return fmt.Errorf("AddPiece: invalid piece type")
	}
	if !IsValidColor(color) {
		return fmt.Errorf("AddPiece: invalid color")
	}

	if color == White {
		b.Sides[White].AddPiece(piece, square)
	} else {
		b.Sides[Black].AddPiece(piece, square)
	}
	return nil
}

func (b *Board) RemovePiece(square Square) error {
	if !IsValidSquare(square) {
		return fmt.Errorf("RemovePiece: invalid square")
	}

	if _, ok := b.Sides[White].PieceAt(square); ok {
		return b.Sides[White].RemovePiece(square)
	}
	if _, ok := b.Sides[Black].PieceAt(square); ok {
		return b.Sides[Black].RemovePiece(square)
	}

	return fmt.Errorf("RemovePiece: no pieces at the square")
}

func (b *Board) GetOccupied() BitBoard {
	return b.Sides[White].GetOccupied() | b.Sides[Black].GetOccupied()
}

func (b *Board) GetSideOccupied(side SideColor) BitBoard {
	switch side {
	case White:
		return b.Sides[White].GetOccupied()
	case Black:
		return b.Sides[Black].GetOccupied()
	default:
		return 0
	}
}

func (b *Board) processMove(
	move Move,
	fromPieceType PieceType,
	fromColor SideColor) error {

	if _, toColor, ok := b.PieceAt(move.To); ok {
		if toColor == fromColor {
			return fmt.Errorf("processMove: cannot move to the square already occupied by the same side")
		}
		if err := b.RemovePiece(move.To); err != nil {
			return fmt.Errorf("processMove: %w", err)
		}
	}
	if err := b.RemovePiece(move.From); err != nil {
		return fmt.Errorf("processMove: %w", err)
	}

	if move.Promotion != nil {
		if err := b.AddPiece(move.To, *move.Promotion, fromColor); err != nil {
			return fmt.Errorf("processMove: %w", err)
		}
	} else {
		if err := b.AddPiece(move.To, fromPieceType, fromColor); err != nil {
			return fmt.Errorf("processMove: %w", err)
		}
	}
	return nil
}

func (b *Board) processCastling(
	castling *CastlingType,
	fromColor SideColor) error {

	if castling == nil {
		return nil
	}

	var rookFrom, rookTo Square

	switch *castling {
	case CastleWhiteKingside:
		rookFrom = whiteKingsideRookSquare
		rookTo = whiteKingsideAfterCastleRookSquare

	case CastleWhiteQueenside:
		rookFrom = whiteQueensideRookSquare
		rookTo = whiteQueensideAfterCastleRookSquare

	case CastleBlackKingside:
		rookFrom = blackKingsideRookSquare
		rookTo = blackKingsideAfterCastleRookSquare

	case CastleBlackQueenside:
		rookFrom = blackQueensideRookSquare
		rookTo = blackQueensideAfterCastleRookSquare

	default:
		return fmt.Errorf("processCastling: invalid castling type")
	}

	if err := b.RemovePiece(rookFrom); err != nil {
		return fmt.Errorf("processCastling: %w", err)
	}

	if err := b.AddPiece(rookTo, Rook, fromColor); err != nil {
		return fmt.Errorf("processCastling: %w", err)
	}

	return nil
}

func (b *Board) processEnPassant(move Move) error {
	if move.EnPassantCaptureSquare == nil {
		return nil
	}
	if err := b.RemovePiece(*move.EnPassantCaptureSquare); err != nil {
		return fmt.Errorf("processEnPassant: %w", err)
	}
	return nil
}

func (b *Board) MakeMove(move Move) error {
	fromPieceType, fromColor, ok := b.PieceAt(move.From)
	if !ok {
		return fmt.Errorf("MakeMove: cannot make move: no piece found at the square")
	}

	if err := b.processMove(move, fromPieceType, fromColor); err != nil {
		return fmt.Errorf("MakeMove: %w", err)
	}

	if err := b.processCastling(move.Castling, fromColor); err != nil {
		return fmt.Errorf("MakeMove: %w", err)
	}

	if err := b.processEnPassant(move); err != nil {
		return fmt.Errorf("MakeMove: %w", err)
	}

	return nil
}
