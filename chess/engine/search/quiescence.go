package search

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine/eval"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"
)

func (h *searchHandler) quiescence(
	position *positionmodel.Position,
	alpha, beta float32) (float32, error) {

	staticPositionEval, err := eval.EvaluatePosition(h.generator, position)
	if err != nil {
		return 0, fmt.Errorf("quiescence: %w", err)
	}
	if position.ActiveColor == board.Black {
		staticPositionEval = -staticPositionEval
	}

	if staticPositionEval >= beta {
		return staticPositionEval, nil
	}
	alpha = max(alpha, staticPositionEval)

	moves, err := h.generator.GenerateActiveMovesFromPosition(position)
	if err != nil {
		return 0, fmt.Errorf("quiescence: %w", err)
	}

	bestEval := staticPositionEval

	for _, move := range moves {
		newPosition, err := position.MakeMoveWithCopy(move)
		if err != nil {
			return 0, fmt.Errorf("quiescence: %w", err)
		}
		eval, err := h.quiescence(&newPosition, -beta, -alpha)
		if err != nil {
			return 0, fmt.Errorf("quiescence: %w", err)
		}
		eval = -eval
		if eval >= beta {
			return eval, nil
		}
		alpha = max(alpha, eval, staticPositionEval)
		bestEval = max(bestEval, eval)
	}
	return bestEval, nil
}
