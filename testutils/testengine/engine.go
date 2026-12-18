package testengine

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/engine/movegen"
	"github.com/tanzor-disco/gondon/testutils/testengine/search"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/position"
)

type Engine struct {
	moveGenerator movegen.MoveGenerator
}

func NewEngine() (Engine, error) {
	moveGenerator, err := movegen.NewMoveGenerator()
	if err != nil {
		return Engine{}, fmt.Errorf("NewEngine: %w", err)
	}
	return Engine{
		moveGenerator: moveGenerator,
	}, nil
}

func (e *Engine) FindBestMoveFromPosition(
	position *positionmodel.Position,
	depth int,
	usePruning, useMoveSort bool) search.SearchResult {
	result, err := search.GetSearchResultFromPosition(&e.moveGenerator, position, depth, usePruning, useMoveSort)
	if err != nil {
		panic(err)
	}
	return result
}
