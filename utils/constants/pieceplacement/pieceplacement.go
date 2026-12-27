package pieceplacement

import (
	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/utils/constants/pieceplacement/piecescores"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"
)

type GameStageWeights struct {
	middleGameWeight float32
	endGameWeight    float32
}

func CalculateGameStageWeights(position *positionmodel.Position) GameStageWeights {
	occupied := position.Board.GetOccupiedSquares()
	var currentGameStageScore int
	for _, square := range occupied {
		piece, _ := position.Board.PieceAt(square)
		currentGameStageScore += piecescores.PiecesGameStageWeights[piece]
	}

	middleGameWeight := float32(currentGameStageScore) / float32(piecescores.InitialGameStageScore)
	return GameStageWeights{middleGameWeight, 1 - middleGameWeight}
}

func GetPiecePlacementScore(
	piece board.PieceType,
	color board.SideColor,
	square board.Square,
	weights GameStageWeights) float32 {

	if color == board.Black {
		square ^= 56
	}

	return float32(piecescores.MiddleGameScores[piece][square])*weights.middleGameWeight +
		float32(piecescores.EndGameScores[piece][square])*weights.endGameWeight
}
