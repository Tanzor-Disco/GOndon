package engine

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/engine/movegen"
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
