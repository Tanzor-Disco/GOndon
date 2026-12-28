package testutils

import (
	"testing"

	"github.com/tanzor-disco/gondon/chess/builder"
	"github.com/tanzor-disco/gondon/uci/input/parser"
	"github.com/tanzor-disco/gondon/utils/models/position"
)

// ParsePosition builds a test position from the arguments of a UCI position command.
func ParsePosition(t testing.TB, input string) position.Position {
	t.Helper()
	command, err := parser.ParseCommand("position " + input)
	if err != nil {
		t.Fatalf("parse position %q: %v", input, err)
	}
	pos, err := builder.BuildPosition(command.(parser.PositionCommand).Position)
	if err != nil {
		t.Fatalf("build position %q: %v", input, err)
	}
	return pos
}
