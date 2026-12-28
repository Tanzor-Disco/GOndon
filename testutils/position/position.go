package position

import (
	"fmt"
	"github.com/tanzor-disco/gondon/chess/builder"
	"github.com/tanzor-disco/gondon/uci/input/parser"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"
	"testing"
)

func CreatePositionFromFen(t *testing.T, fen string) *positionmodel.Position {
	commandString := fmt.Sprintf("position fen %s", fen)
	cmd, err := parser.ParseCommand(commandString)
	if err != nil {
		t.Fatal(err)
	}
	builderPos := cmd.(parser.PositionCommand).Position
	position, err := builder.BuildPosition(builderPos)
	if err != nil {
		t.Fatal(err)
	}
	return &position
}
