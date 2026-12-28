package movegen_test

import (
	"testing"

	"github.com/tanzor-disco/gondon/chess/engine/movegen"
	"github.com/tanzor-disco/gondon/testutils"
	"github.com/tanzor-disco/gondon/utils/models/position"
)

// Perft counts legal move sequences of exactly the requested length.
func perft(t *testing.T, generator *movegen.MoveGenerator, pos position.Position, depth int) int {
	t.Helper()
	moves, err := generator.GenerateMovesFromPosition(&pos)
	if err != nil {
		t.Fatal(err)
	}
	if depth == 1 {
		return len(moves)
	}
	nodes := 0
	for _, move := range moves {
		next, err := pos.MakeMoveWithCopy(move)
		if err != nil {
			t.Fatalf("apply %s at depth %d: %v", moveNotation(t, move), depth, err)
		}
		nodes += perft(t, generator, next, depth-1)
	}
	return nodes
}

func TestPerft(t *testing.T) {
	generator, err := movegen.NewMoveGenerator()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, position string
		nodes          []int
	}{
		{"initial position", "startpos", []int{20, 400, 8902, 197281}},
		{
			"Kiwipete",
			"fen r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
			[]int{48, 2039, 97862},
		},
		{
			"rook and pawn endgame",
			"fen 8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1",
			[]int{14, 191, 2812, 43238},
		},
		{
			"promotions and castling",
			"fen rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8",
			[]int{44, 1486, 62379},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pos := testutils.ParsePosition(t, tc.position)
			for i, want := range tc.nodes {
				depth := i + 1
				if got := perft(t, &generator, pos, depth); got != want {
					t.Fatalf("depth %d: got %d nodes, want %d", depth, got, want)
				}
			}
		})
	}
}
