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

	engine.FindBestMoveFromPosition(position, 5) //edit later
	return nil
}
