package search

import (
	"fmt"
	"math"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine/movegen"
	"github.com/tanzor-disco/gondon/utils/models/position"
)

type searchStats struct {
	nodes       int
	betaCutoffs int
	evalCalls   int
}

type searchHandler struct {
	generator *movegen.MoveGenerator
	stats     searchStats
}

func newSearchHandler(generator *movegen.MoveGenerator) searchHandler {
	return searchHandler{
		generator: generator,
	}
}

func GetSearchResultFromPosition(
	generator *movegen.MoveGenerator,
	position *position.Position,
	depth int) (SearchResult, error) {

	handler := newSearchHandler(generator)
	result, err := handler.getPositionEvaluation(position, depth, math.MinInt, math.MaxInt, make([]board.Move, 0, depth))
	if err != nil {
		return SearchResult{}, fmt.Errorf("FindBestMoveFromPosition: %w", err)
	}

	if position.ActiveColor == board.Black {
		result.Eval = -result.Eval
	}

	fmt.Printf("%+v\n", handler.stats)
	return result, nil
}
