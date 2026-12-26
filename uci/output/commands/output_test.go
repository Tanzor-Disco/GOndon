package commands_test

import (
	"strings"
	"testing"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine/search"
	"github.com/tanzor-disco/gondon/uci/output/commands"
)

func TestHandshake(t *testing.T) {
	uci := commands.UCIOutput{}.GetOutput()
	if !strings.HasPrefix(uci, "id name GOndon ") || !strings.Contains(uci, "\nid author ") || !strings.HasSuffix(uci, "\nuciok\n") {
		t.Errorf("unexpected UCI handshake: %q", uci)
	}
	if got := (commands.ReadyOutput{}).GetOutput(); got != "readyok\n" {
		t.Errorf("isready response = %q, want readyok followed by newline", got)
	}
}

func TestGoOutput(t *testing.T) {
	result := search.SearchResult{
		Eval: -42.5,
		Moves: []board.Move{
			{From: board.A7, To: board.A8, Promotion: new(board.Knight)},
			{From: board.H8, To: board.G8},
		},
	}
	want := "info depth 2 score cp -43 pv a7a8n h8g8\nbestmove a7a8n\n"
	if got := commands.NewGoOutput(result, 2).GetOutput(); got != want {
		t.Errorf("go output = %q, want %q", got, want)
	}
}
