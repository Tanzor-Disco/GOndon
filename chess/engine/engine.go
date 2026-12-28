package engine

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/engine/gamepositions"
	"github.com/tanzor-disco/gondon/chess/engine/hashing"
	"github.com/tanzor-disco/gondon/chess/engine/movegen"
	"github.com/tanzor-disco/gondon/chess/engine/search"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"
)

type Engine struct {
	moveGenerator movegen.MoveGenerator
	gamePositions gamepositions.GamePositions
}

func NewEngine() (Engine, error) {
	moveGenerator, err := movegen.NewMoveGenerator()
	if err != nil {
		return Engine{}, fmt.Errorf("NewEngine: %w", err)
	}

	positionHasher := hashing.NewPositionHasher()
	gamePositions := gamepositions.NewGamePositions(&positionHasher)
	return Engine{
		moveGenerator: moveGenerator,
		gamePositions: gamePositions,
	}, nil
}

func (e *Engine) FindBestMovesFromPosition(position *positionmodel.Position, depth int) (search.SearchResult, error) {
	e.gamePositions.CountPosition(position)
	result, err := search.GetSearchResultFromPosition(&e.moveGenerator, &e.gamePositions, position, depth)
	if err != nil {
		return search.SearchResult{}, fmt.Errorf("FindBestMovesFromPosition: %w", err)
	}

	return result, nil
}
