package movescoring

import (
	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/utils/constants/piecevalues"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/position"
)

func calcScore(position *positionmodel.Position, move board.Move) int {
	pieceFrom, _, _ := position.Board.PieceAt(move.From)
	pieceTo, _, ok := position.Board.PieceAt(move.To)
	if !ok {
		return 0
	}
	return 10*piecevalues.Pieces[pieceTo] - piecevalues.Pieces[pieceFrom]
}

func scoreMovesBasedOnCaptures(position *positionmodel.Position, moves []board.Move) []int {
	scores := make([]int, 0, len(moves))
	for _, move := range moves {
		score := calcScore(position, move)
		scores = append(scores, score)
	}
	return scores
}
