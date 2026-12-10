package apphandlers

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/engine"
	"github.com/tanzor-disco/gondon/uci/output/writer"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/position"
)

func HandleGoCommand(
	writer *writer.UCIWriter,
	position *positionmodel.Position,
	engine *engine.Engine) error {

	if position == nil {
		return fmt.Errorf("HandleGoCommand: given nil position as an argument")
	}

	// moves, err := generator..GenerateMovesFromPosition(position)
	// if err != nil {
	// 	return fmt.Errorf("HandleGoCommand: %w", err)
	// }
	// fmt.Println(moves)
	return nil
}
