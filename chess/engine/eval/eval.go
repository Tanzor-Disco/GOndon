package eval

import (
	"github.com/tanzor-disco/gondon/chess/engine/eval/material"
	"github.com/tanzor-disco/gondon/chess/engine/eval/pst"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/position"
)

const (
	materialEvalWeight   = 1
	positionalEvalWeight = 1
)

func EvaluatePosition(position *positionmodel.Position) float32 {
	materialEval := material.EvaluateMaterialDifference(position)
	positionalEval := pst.EvaluatePiecePlacement(position)
	return float32(materialEval*materialEvalWeight) +
		positionalEval*positionalEvalWeight
}
