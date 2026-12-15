package pst

import (
	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/utils/constants/pieceplacement"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/position"
)

func EvaluatePiecePlacement(position *positionmodel.Position) int {
	whiteScore := evaluateSidePiecePlacement(position.Board.Sides[board.White])
	blackScore := evaluateSidePiecePlacement(position.Board.Sides[board.Black])
	return whiteScore - blackScore
}

func evaluateSidePiecePlacement(side board.Side) int {
	var score int
	for piece, pieceBitBoard := range side.Pieces {
		score += evaluatePieceBitboard(board.PieceType(piece), pieceBitBoard, side.Color)
	}
	return score
}

func evaluatePieceBitboard(piece board.PieceType, bitboard board.BitBoard, color board.SideColor) int {
	var score int
	squares := bitboard.GetOccupiedSquares()
	for _, square := range squares {
		score += pieceplacement.GetPiecePlacementScore(piece, square, color)
	}
	return score
}
