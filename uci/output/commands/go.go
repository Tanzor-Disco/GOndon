package commands

import (
	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine/search"

	"fmt"
	"math"
	"strings"
)

type goOutput struct {
	searchResult search.SearchResult
	depth        int
}

func NewGoOutput(result search.SearchResult, depth int) goOutput {
	return goOutput{result, depth}
}

func getMoveString(move board.Move) string {
	fromSquare := board.SquareToString[move.From]
	toSquare := board.SquareToString[move.To]
	var promotion string
	if move.Promotion != nil {
		promotion = board.PieceToString[*move.Promotion]
	}

	return fromSquare + toSquare + promotion
}

func getMovesString(moves []board.Move) string {
	var builder strings.Builder

	for moveIdx, move := range moves {
		if moveIdx > 0 {
			builder.WriteString(" ")
		}
		moveString := getMoveString(move)
		builder.WriteString(moveString)
	}
	return builder.String()
}

func (o goOutput) GetOutput() string {
	moves := getMovesString(o.searchResult.Moves)
	bestMove := getMoveString(o.searchResult.Moves[0])

	eval := int(math.Round(float64(o.searchResult.Eval)))
	return fmt.Sprintf(
		"info depth %d score cp %d pv %s\nbestmove %s\n",
		o.depth, eval, moves, bestMove,
	)
}
