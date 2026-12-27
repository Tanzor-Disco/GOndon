package eval

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/engine/eval/material"
	"github.com/tanzor-disco/gondon/chess/engine/eval/mobility"
	"github.com/tanzor-disco/gondon/chess/engine/eval/pst"
	"github.com/tanzor-disco/gondon/chess/engine/movegen"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"
)

const (
	materialEvalWeight   = 1
	positionalEvalWeight = 1
	mobilityEvalWeight   = 1
)

func EvaluatePosition(generator *movegen.MoveGenerator, position *positionmodel.Position) (float32, error) {
	materialEval := material.EvaluateMaterialDifference(position)
	positionalEval := pst.EvaluatePiecePlacement(position)
	mobilityEval, err := mobility.EvaluatePieceActivity(generator, position)
	if err != nil {
		return 0, fmt.Errorf("EvaluatePosition: %w", err)
	}
	return float32(materialEval*materialEvalWeight) +
		positionalEval*positionalEvalWeight +
		float32(mobilityEval*mobilityEvalWeight), nil
}
