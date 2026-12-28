package search

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine/gamepositions"
	"github.com/tanzor-disco/gondon/chess/engine/movegen"
	position "github.com/tanzor-disco/gondon/utils/models/builderposition"
)

const (
	minPositionEval = -1_000_000
	maxPositionEval = 1_000_000
)

type searchHandler struct {
	generator     *movegen.MoveGenerator
	gamePositions *gamepositions.GamePositions
}

func newSearchHandler(
	generator *movegen.MoveGenerator,
	gamePositions *gamepositions.GamePositions) searchHandler {
	return searchHandler{
		generator:     generator,
		gamePositions: gamePositions,
	}
}

func GetSearchResultFromPosition(
	generator *movegen.MoveGenerator,
	gamePositions *gamepositions.GamePositions,
	position *position.Position,
	depth int) (SearchResult, error) {

	handler := newSearchHandler(generator, gamePositions)
	result, err := handler.getPositionEvaluation(position, depth, minPositionEval, maxPositionEval, make([]board.Move, 0, depth))
	if err != nil {
		return SearchResult{}, fmt.Errorf("FindBestMoveFromPosition: %w", err)
	}

	if position.ActiveColor == board.Black {
		result.Eval = -result.Eval
	}

	return result, nil
}
