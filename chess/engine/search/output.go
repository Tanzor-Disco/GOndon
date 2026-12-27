package search

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine/movegen"
	position "github.com/tanzor-disco/gondon/utils/models/builderposition"
)

const (
	minPositionEval = -1_000_000
	maxPositionEval = 1_000_000
)

type searchHandler struct {
	generator *movegen.MoveGenerator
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
	result, err := handler.getPositionEvaluation(position, depth, minPositionEval, maxPositionEval, make([]board.Move, 0, depth))
	if err != nil {
		return SearchResult{}, fmt.Errorf("FindBestMoveFromPosition: %w", err)
	}

	if position.ActiveColor == board.Black {
		result.Eval = -result.Eval
	}

	return result, nil
}
