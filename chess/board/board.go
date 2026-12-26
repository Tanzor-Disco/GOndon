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

	whiteKingInitialSquare              = E1
	whiteKingAfterKingsideCastleSquare  = G1
	whiteKingAfterQueensideCastleSquare = C1

	blackKingInitialSquare              = E8
	blackKingAfterKingsideCastleSquare  = G8
	blackKingAfterQueensideCastleSquare = C8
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

func (b *Board) PieceAt(square Square) (PieceType, SideColor) {
	if !IsValidSquare(square) {
		return NoPiece, NoColor
	}

	pieceType, ok := b.Sides[Black].PieceAt(square)
	if ok {
		return pieceType, Black
	}

	pieceType, ok = b.Sides[White].PieceAt(square)
	if ok {
		return pieceType, White
	}

	return NoPiece, NoColor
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

	if piece, _ := b.Sides[White].PieceAt(square); piece != NoPiece {
		return b.Sides[White].RemovePiece(square)
	}
	if piece, _ := b.Sides[Black].PieceAt(square); piece != NoPiece {
		return b.Sides[Black].RemovePiece(square)
	}

	return fmt.Errorf("RemovePiece: no pieces at the square")
}

func (b *Board) GetOccupiedBitBoard() BitBoard {
	return b.Sides[White].GetOccupiedBitBoard() | b.Sides[Black].GetOccupiedBitBoard()
}

func (b *Board) GetOccupiedSquares() []Square {
	return b.GetOccupiedBitBoard().GetOccupiedSquares()
}

func (b *Board) GetSideOccupiedBitBoard(side SideColor) BitBoard {
	switch side {
	case White:
		return b.Sides[White].GetOccupiedBitBoard()
	case Black:
		return b.Sides[Black].GetOccupiedBitBoard()
	default:
		return 0
	}
}

func (b *Board) GetSideOccupiedSquares(side SideColor) []Square {
	return b.GetSideOccupiedBitBoard(side).GetOccupiedSquares()
}

func (b *Board) processMove(
	move Move,
	fromPieceType PieceType,
	fromColor SideColor) error {

	if toPiece, toColor := b.PieceAt(move.To); toPiece != NoPiece {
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

func (b *Board) processCastling(move Move) error {

	pieceFrom, color := b.PieceAt(move.From)
	if pieceFrom != King {
		return nil
	}

	var removeSquare, addSquare Square

	switch {
	case move.From == whiteKingInitialSquare &&
		move.To == whiteKingAfterKingsideCastleSquare:
		removeSquare = whiteKingsideRookSquare
		addSquare = whiteKingsideAfterCastleRookSquare

	case move.From == whiteKingInitialSquare &&
		move.To == whiteKingAfterQueensideCastleSquare:
		removeSquare = whiteQueensideRookSquare
		addSquare = whiteQueensideAfterCastleRookSquare

	case move.From == blackKingInitialSquare &&
		move.To == blackKingAfterKingsideCastleSquare:
		removeSquare = blackKingsideRookSquare
		addSquare = blackKingsideAfterCastleRookSquare

	case move.From == blackKingInitialSquare &&
		move.To == blackKingAfterQueensideCastleSquare:
		removeSquare = blackQueensideRookSquare
		addSquare = blackQueensideAfterCastleRookSquare

	default:
		return nil
	}

	if err := b.RemovePiece(removeSquare); err != nil {
		return fmt.Errorf("processCastling: %w", err)
	}
	if err := b.AddPiece(addSquare, Rook, color); err != nil {
		return fmt.Errorf("processCastling: %w", err)
	}

	return nil
}

func (b *Board) processEnPassant(move Move) error {
	fromPiece, _ := b.PieceAt(move.From)
	toPiece, _ := b.PieceAt(move.To)

	fromRank, fromFile, err := GetRankAndFileFromSquare(move.From)
	if err != nil {
		return fmt.Errorf("processEnPassant: %w", err)
	}
	_, toFile, err := GetRankAndFileFromSquare(move.To)
	if err != nil {
		return fmt.Errorf("processEnPassant: %w", err)
	}

	if fromPiece != Pawn ||
		toPiece != NoPiece ||
		toFile == fromFile {
		return nil
	}

	enPassantRemoveSquare, err := GetSquareFromRankAndFile(fromRank, toFile)
	if err != nil {
		return fmt.Errorf("processEnPassant: %w", err)
	}
	if err := b.RemovePiece(enPassantRemoveSquare); err != nil {
		return fmt.Errorf("processEnPassant: %w", err)
	}
	return nil
}

func (b *Board) MakeMove(move Move) error {
	fromPieceType, fromColor := b.PieceAt(move.From)
	if fromPieceType == NoPiece {
		return fmt.Errorf("MakeMove: cannot make move: no piece found at the square")
	}

	if err := b.processCastling(move); err != nil {
		return fmt.Errorf("MakeMove: %w", err)
	}

	if err := b.processEnPassant(move); err != nil {
		return fmt.Errorf("MakeMove: %w", err)
	}

	if err := b.processMove(move, fromPieceType, fromColor); err != nil {
		return fmt.Errorf("MakeMove: %w", err)
	}

	return nil
}
