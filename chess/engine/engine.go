package engine

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/engine/movegen"
	"github.com/tanzor-disco/gondon/chess/engine/search"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"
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

func (e *Engine) FindBestMovesFromPosition(position *positionmodel.Position, depth int) (search.SearchResult, error) {
	result, err := search.GetSearchResultFromPosition(&e.moveGenerator, position, depth)
	if err != nil {
		return search.SearchResult{}, fmt.Errorf("FindBestMovesFromPosition: %w", err)
	}

	return result, nil
}
