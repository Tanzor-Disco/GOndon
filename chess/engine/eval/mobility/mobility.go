package mobility

import (
	"fmt"
	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine/movegen"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"
)

func getSquareCounts(moves []board.Move) map[board.Square]int {
	squareCounts := make(map[board.Square]int)

	for _, move := range moves {
		squareCounts[move.From]++
	}
	return squareCounts
}

func notEvaluatedPiece(piece board.PieceType) bool {
	return piece == board.King || piece == board.Pawn
}

func getPositionMobilityScore(position *positionmodel.Position, squareCounts map[board.Square]int) int {
	var score int
	for square, count := range squareCounts {
		piece, _ := position.Board.PieceAt(square)
		if notEvaluatedPiece(piece) {
			continue
		}
		score += mobilityScores[piece][count]
	}
	return score
}

func EvaluatePieceActivity(generator *movegen.MoveGenerator, position *positionmodel.Position) (int, error) {
	moves, err := generator.GenerateMovesFromPosition(position)
	if err != nil {
		return 0, fmt.Errorf("EvaluatePieceActivity: %w", err)
	}
	squareCounts := getSquareCounts(moves)
	return getPositionMobilityScore(position, squareCounts), nil
}
