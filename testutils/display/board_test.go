package display_test

import (
	"testing"

	"github.com/tanzor-disco/gondon/testutils"
	"github.com/tanzor-disco/gondon/testutils/display"
)

func TestDisplayBoard(t *testing.T) {
	pos := testutils.ParsePosition(t, "startpos moves e2e4 c7c5")
	got, err := display.DisplayBoard(pos.Board)
	if err != nil {
		t.Fatal(err)
	}
	const want = `rnbqkbnr
pp.ppppp
........
..p.....
....P...
........
PPPP.PPP
RNBQKBNR`
	if got != want {
		t.Errorf("board:\n%s\nwant:\n%s", got, want)
	}
}
