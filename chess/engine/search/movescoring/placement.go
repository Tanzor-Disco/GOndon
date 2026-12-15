package movescoring

import (
	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/utils/constants/pieceplacement"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/position"
)

func scoreMove(position *positionmodel.Position, move board.Move) int {
	piece, _, _ := position.Board.PieceAt(move.From)
	return pieceplacement.GetPiecePlacementScore(piece, move.To, position.ActiveColor)
}

func scoreMovesBasedOnPlacement(position *positionmodel.Position, moves []board.Move) []int {
	scores := make([]int, 0, len(moves))
	for _, move := range moves {
		score := scoreMove(position, move)
		scores = append(scores, score)
	}
	return scores
}
