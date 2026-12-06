package pawn

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/attacks"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/position"
)

const (
	whitePawnStartRank board.BitBoard = 255 << 8
	blackPawnStartRank board.BitBoard = 255 << 48
	whitePromotionZone board.BitBoard = 255 << 56
	blackPromotionZone board.BitBoard = 255
)

func filterPawnCaptures(enemies board.BitBoard, pseudo board.BitBoard, enPassant *board.Square) (board.BitBoard, error) {
	if enPassant != nil {
		if err := enemies.SetPiece(*enPassant); err != nil {
			return 0, fmt.Errorf("processEnPassant: %w", err)
		}
	}

	pseudo &= enemies
	return pseudo, nil
}

func isOnPawnStartRank(candidateSquare board.Square, color board.SideColor) bool {
	isAtBlackStartRank := blackPawnStartRank&(1<<candidateSquare) != 0
	isAtWhiteStartRank := whitePawnStartRank&(1<<candidateSquare) != 0
	if (color == board.White && isAtWhiteStartRank) ||
		(color == board.Black && isAtBlackStartRank) {
		return true
	}
	return false
}

func processForwardMoves(
	occupied board.BitBoard,
	pseudo board.BitBoard,
	candidateSquare board.Square,
	color board.SideColor) (board.BitBoard, error) {

	var firstForwardMove board.Square
	var secondForwardMove board.Square

	switch color {
	case board.White:
		firstForwardMove = candidateSquare + 8
		secondForwardMove = candidateSquare + 16
	case board.Black:
		firstForwardMove = candidateSquare - 8
		secondForwardMove = candidateSquare - 16

	}

	if !board.IsValidSquare(firstForwardMove) || occupied.HasPieceAtSquare(firstForwardMove) {
		return pseudo, nil
	}
	if err := pseudo.SetPiece(firstForwardMove); err != nil {
		return 0, fmt.Errorf("processForwardMoves: %w", err)
	}

	if board.IsValidSquare(secondForwardMove) &&
		!occupied.HasPieceAtSquare(secondForwardMove) &&
		isOnPawnStartRank(candidateSquare, color) {
		if err := pseudo.SetPiece(secondForwardMove); err != nil {
			return 0, fmt.Errorf("processForwardMoves: %w", err)
		}
	}
	return pseudo, nil
}

func hasPromotion(square board.Square) bool {
	promotionZones := whitePromotionZone | blackPromotionZone
	return promotionZones&(1<<square) != 0
}

func getPromotionVariations(from, to board.Square) []board.Move {
	pieces := []board.PieceType{
		board.Queen, board.Rook, board.Bishop, board.Knight,
	}
	moves := make([]board.Move, 0, len(pieces))
	for _, piece := range pieces {
		move := board.NewMove(from, to, &piece, nil, nil)
		moves = append(moves, move)
	}
	return moves
}

func getEnPassantCaptureSquare(position *positionmodel.Position, from, to board.Square) (*board.Square, error) {

	if _, _, ok := position.Board.PieceAt(to); ok {
		return nil, nil
	}

	fromRank, fromFile, err := board.GetRankAndFileFromSquare(from)
	if err != nil {
		return nil, fmt.Errorf("getEnPassantCaptureSquare: %w", err)
	}

	_, toFile, err := board.GetRankAndFileFromSquare(to)
	if err != nil {
		return nil, fmt.Errorf("getEnPassantCaptureSquare: %w", err)
	}

	if fromFile == toFile {
		return nil, nil
	}

	square, err := board.GetSquareFromRankAndFile(fromRank, toFile)
	if err != nil {
		return nil, fmt.Errorf("getEnPassantCaptureSquare: %w", err)
	}
	return &square, nil
}

func getMovesFromSquareAndBitboardWithPromotion(
	position *positionmodel.Position,
	from board.Square,
	legal board.BitBoard) ([]board.Move, error) {

	var moves []board.Move
	toSquares := legal.GetOccupiedSquares()
	for _, square := range toSquares {
		if hasPromotion(square) {
			squareMoves := getPromotionVariations(from, square)
			moves = append(moves, squareMoves...)
			continue
		}
		enPassantCaptureSquare, err := getEnPassantCaptureSquare(position, from, square)
		if err != nil {
			return []board.Move{}, fmt.Errorf("getMovesFromSquareAndBitboardWithPromotion: %w", err)
		}
		move := board.NewMove(from, square, nil, nil, enPassantCaptureSquare)
		moves = append(moves, move)
	}
	return moves, nil
}

func GetPseudoLegalMovesFromPawnCandidate(
	candidate attacks.AttackCandidate,
	legal, enemies, occupied board.BitBoard,
	position *positionmodel.Position) ([]board.Move, error) {

	if candidate.Piece != board.Pawn {
		return []board.Move{}, fmt.Errorf("GetPseudoLegalMovesFromPawnCandidate: invalid piece passed: expected pawn, got: %v", candidate.Piece)
	}
	legal, err := filterPawnCaptures(enemies, legal, position.EnPassant)
	if err != nil {
		return []board.Move{}, fmt.Errorf("GetPseudoLegalMovesFromPawn: %w", err)
	}
	legal, err = processForwardMoves(occupied, legal, candidate.From, position.ActiveColor)
	if err != nil {
		return []board.Move{}, fmt.Errorf("GetPseudoLegalMovesFromPawn: %w", err)
	}

	moves, err := getMovesFromSquareAndBitboardWithPromotion(position, candidate.From, legal)
	if err != nil {
		return []board.Move{}, fmt.Errorf("GetPseudoLegalMovesFromPawnCandidate: %w", err)
	}
	return moves, nil
}
