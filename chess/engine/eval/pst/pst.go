package pst

import (
	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine/eval/pst/scores"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/position"
)

func EvaluatePiecePlacement(position *positionmodel.Position) int {
	whiteScore := evaluateSidePiecePlacement(position.Board.White)
	blackScore := evaluateSidePiecePlacement(position.Board.Black)
	return whiteScore - blackScore
}

func evaluateSidePiecePlacement(side board.Side) int {
	var score int
	for piece, pieceBitBoard := range side.Pieces {
		score += evaluatePieceBitboard(board.PieceType(piece), pieceBitBoard)
	}
	return score
}

func evaluatePieceBitboard(piece board.PieceType, bitboard board.BitBoard) int {
	var score int
	squares := bitboard.GetOccupiedSquares()
	for _, square := range squares {
		score += evaluatePieceSquare(piece, square)
	}
	return score
}

func evaluatePieceSquare(piece board.PieceType, square board.Square) int {
	return scores.PieceScores[piece][square]
}
