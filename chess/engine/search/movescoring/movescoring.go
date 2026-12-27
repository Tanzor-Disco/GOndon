package movescoring

import (
	"github.com/tanzor-disco/gondon/chess/board"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"
	"slices"
)

const (
	captureWeight   = 1
	placementWeight = 1
)

type movePair struct {
	move  board.Move
	score float32
}

func getMovesOverallScore(position *positionmodel.Position, moves []board.Move) []float32 {
	captureScores := scoreMovesBasedOnCaptures(position, moves)
	placementScores := scoreMovesBasedOnPlacement(position, moves)

	overallScores := make([]float32, 0, len(moves))
	for moveIdx := range moves {
		overallMoveScore := float32(captureWeight*captureScores[moveIdx]) +
			placementWeight*placementScores[moveIdx]

		overallScores = append(overallScores, overallMoveScore)
	}
	return overallScores
}

func getMovePairs(moves []board.Move, overallScores []float32) []movePair {
	pairs := make([]movePair, 0, len(moves))
	for moveIdx, move := range moves {
		score := overallScores[moveIdx]
		pair := movePair{move, score}
		pairs = append(pairs, pair)
	}
	return pairs
}

func sortMovesByScore(moves []board.Move, overallScores []float32) []board.Move {
	pairs := getMovePairs(moves, overallScores)
	slices.SortFunc(pairs, func(a, b movePair) int {
		if a.score > b.score {
			return -1
		}
		if a.score == b.score {
			return 0
		}
		return 1
	})
	sortedMoves := make([]board.Move, 0, len(moves))
	for _, pair := range pairs {
		sortedMoves = append(sortedMoves, pair.move)
	}
	return sortedMoves
}

func GetMovesSortedByScore(position *positionmodel.Position, moves []board.Move) []board.Move {
	overallScores := getMovesOverallScore(position, moves)
	sortedMoves := sortMovesByScore(moves, overallScores)
	return sortedMoves
}
