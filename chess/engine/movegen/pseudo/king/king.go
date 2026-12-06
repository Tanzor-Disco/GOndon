package king

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/attacks"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/position"
)

const (
	whiteKingsideKingPath   board.BitBoard = 0b111 << board.E1
	whiteKingsideEmptyPath  board.BitBoard = 0b11 << board.F1
	whiteQueensideKingPath  board.BitBoard = 0b111 << board.C1
	whiteQueensideEmptyPath board.BitBoard = 0b111 << board.B1

	blackKingsideKingPath   board.BitBoard = 0b111 << board.E8
	blackKingsideEmptyPath  board.BitBoard = 0b11 << board.F8
	blackQueensideKingPath  board.BitBoard = 0b111 << board.C8
	blackQueensideEmptyPath board.BitBoard = 0b111 << board.B8

	whiteKingsideCastleSquare  board.Square = board.G1
	whiteQueensideCastleSquare board.Square = board.C1
	blackKingsideCastleSquare  board.Square = board.G8
	blackQueensideCastleSquare board.Square = board.C8

	whiteKingStartSquare board.Square = board.E1
	blackKingStartSquare board.Square = board.E8
)

func checkWhiteKingside(occupied, enemyAttacks board.BitBoard) bool {
	if enemyAttacks&whiteKingsideKingPath != 0 ||
		occupied&whiteKingsideEmptyPath != 0 {
		return false
	}
	return true
}

func checkWhiteQueenside(occupied, enemyAttacks board.BitBoard) bool {
	if enemyAttacks&whiteQueensideKingPath != 0 ||
		occupied&whiteQueensideEmptyPath != 0 {
		return false
	}
	return true
}

func checkBlackKingside(occupied, enemyAttacks board.BitBoard) bool {
	if enemyAttacks&blackKingsideKingPath != 0 ||
		occupied&blackKingsideEmptyPath != 0 {
		return false
	}
	return true
}

func checkBlackQueenside(occupied, enemyAttacks board.BitBoard) bool {
	if enemyAttacks&blackQueensideKingPath != 0 ||
		occupied&blackQueensideEmptyPath != 0 {
		return false
	}
	return true
}

func processCastling(
	pseudo board.BitBoard,
	occupied, enemyAttacks board.BitBoard,
	position *positionmodel.Position) (board.BitBoard, error) {
	color, castling := position.ActiveColor, position.Castling

	if color == board.White && castling.WhiteKingside && checkWhiteKingside(occupied, enemyAttacks) {
		if err := pseudo.SetPiece(whiteKingsideCastleSquare); err != nil {
			return 0, fmt.Errorf("processCastling: %w", err)
		}
	}

	if color == board.White && castling.WhiteQueenside && checkWhiteQueenside(occupied, enemyAttacks) {
		if err := pseudo.SetPiece(whiteQueensideCastleSquare); err != nil {
			return 0, fmt.Errorf("processCastling: %w", err)
		}
	}

	if color == board.Black && castling.BlackKingside && checkBlackKingside(occupied, enemyAttacks) {
		if err := pseudo.SetPiece(blackKingsideCastleSquare); err != nil {
			return 0, fmt.Errorf("processCastling: %w", err)
		}
	}

	if color == board.Black && castling.BlackQueenside && checkBlackQueenside(occupied, enemyAttacks) {
		if err := pseudo.SetPiece(blackQueensideCastleSquare); err != nil {
			return 0, fmt.Errorf("processCastling: %w", err)
		}
	}
	return pseudo, nil
}

func getMoveFromSquares(from, to board.Square) board.Move {
	var castling *board.CastlingType

	switch {
	case from == whiteKingStartSquare && to == whiteKingsideCastleSquare:
		temp := board.CastleWhiteKingside
		castling = &temp

	case from == whiteKingStartSquare && to == whiteQueensideCastleSquare:
		temp := board.CastleWhiteQueenside
		castling = &temp

	case from == blackKingStartSquare && to == blackKingsideCastleSquare:
		temp := board.CastleBlackKingside
		castling = &temp

	case from == blackKingStartSquare && to == blackQueensideCastleSquare:
		temp := board.CastleBlackQueenside
		castling = &temp
	}

	move := board.NewMove(from, to, nil, castling, nil)
	return move
}

func getPseudoLegalMovesFromSquareAndBitboard(from board.Square, pseudo board.BitBoard) []board.Move {
	toSquares := pseudo.GetOccupiedSquares()
	moves := make([]board.Move, 0, len(toSquares))
	for _, to := range toSquares {
		move := getMoveFromSquares(from, to)
		moves = append(moves, move)
	}
	return moves
}

func GetPseudoLegalMovesFromKingCandidate(
	candidate attacks.AttackCandidate,
	pseudo, occupied, enemyAttacks board.BitBoard,
	position *positionmodel.Position) ([]board.Move, error) {

	pseudo, err := processCastling(pseudo, occupied, enemyAttacks, position)
	if err != nil {
		return []board.Move{}, fmt.Errorf("GetPseudoLegalMovesFromKingCandidate: %w", err)
	}

	moves := getPseudoLegalMovesFromSquareAndBitboard(candidate.From, pseudo)
	return moves, nil
}
