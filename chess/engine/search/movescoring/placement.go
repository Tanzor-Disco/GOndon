package movescoring

import (
	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/utils/constants/pieceplacement"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"
)

func scoreMove(
	position *positionmodel.Position,
	weights pieceplacement.GameStageWeights,
	move board.Move) float32 {
	piece, _ := position.Board.PieceAt(move.From)
	return pieceplacement.GetPiecePlacementScore(piece, position.ActiveColor, move.To, weights)
}

func scoreMovesBasedOnPlacement(position *positionmodel.Position, moves []board.Move) []float32 {
	scores := make([]float32, 0, len(moves))

	gameStageWeights := pieceplacement.CalculateGameStageWeights(position)
	for _, move := range moves {
		score := scoreMove(position, gameStageWeights, move)
		scores = append(scores, score)
	}
	return scores
}
