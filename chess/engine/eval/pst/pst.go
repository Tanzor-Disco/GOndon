package pst

import (
	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/utils/constants/pieceplacement"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"
)

func EvaluatePiecePlacement(position *positionmodel.Position) float32 {
	gameStageWeights := pieceplacement.CalculateGameStageWeights(position)

	whiteScore := evaluateSidePiecePlacement(position.Board.Sides[board.White], gameStageWeights)
	blackScore := evaluateSidePiecePlacement(position.Board.Sides[board.Black], gameStageWeights)
	return whiteScore - blackScore
}

func evaluateSidePiecePlacement(
	side board.Side,
	weights pieceplacement.GameStageWeights) float32 {

	var score float32
	for piece, pieceBitBoard := range side.Pieces {
		score += evaluatePieceBitboard(board.PieceType(piece), pieceBitBoard, side.Color, weights)
	}
	return score
}

func evaluatePieceBitboard(
	piece board.PieceType,
	bitboard board.BitBoard,
	color board.SideColor,
	weights pieceplacement.GameStageWeights) float32 {

	var score float32
	squares := bitboard.GetOccupiedSquares()
	for _, square := range squares {
		score += pieceplacement.GetPiecePlacementScore(piece, color, square, weights)
	}
	return score
}
