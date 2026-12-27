package position

import(
	"testing"
	"github.com/tanzor-disco/gondon/uci/input/parser"
	"github.com/tanzor-disco/gondon/chess/builder"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/position"
	"fmt"
)

func CreatePositionFromFen(t *testing.T,fen string) *positionmodel.Position{
	commandString := fmt.Sprintf("position fen %s",fen)
	cmd,err := parser.ParseCommand(commandString)
	if err != nil{
		t.Fatal(err)
	}
	builderPos := cmd.(parser.PositionCommand).Position
	position,err := builder.BuildPosition(builderPos)
	if err != nil{
		t.Fatal(err)
	}
	return &position
}
