package apphandlers

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/builder"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"

	"github.com/tanzor-disco/gondon/uci/input/parser"
)

func HandlePositionCommand(parserPosition parser.PositionCommand) (positionmodel.Position, error) {
	position, err := builder.BuildPosition(parserPosition.Position)
	if err != nil {
		return positionmodel.Position{}, fmt.Errorf("HandlePositionCommand: %w", err)
	}
	return position, nil
}
