package engine

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/engine/movegen"
	"github.com/tanzor-disco/gondon/chess/engine/search"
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

func (e *Engine) FindBestMoveFromPosition(position *positionmodel.Position) {
	eval, _ := search.GetSearchResultFromPosition(&e.moveGenerator, position, 7) //change to depth here
	fmt.Printf("eval is %d\n", eval)
}
