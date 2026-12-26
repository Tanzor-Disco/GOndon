package engine_test

import (
	"testing"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine"
	"github.com/tanzor-disco/gondon/chess/engine/eval"
	"github.com/tanzor-disco/gondon/chess/engine/movegen"
	"github.com/tanzor-disco/gondon/testutils"
)

func TestFindBestMovesFromPosition(t *testing.T) {
	e, err := engine.NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, position string
		wantMove       *board.Move
		wantScore      float32
	}{
		{
			"black mates in one", "startpos moves f2f3 e7e5 g2g4",
			&board.Move{From: board.D8, To: board.H4}, -30000,
		},
		{
			"white mates in one", "startpos moves e2e4 f7f6 d2d4 g7g5",
			&board.Move{From: board.D1, To: board.H5}, 30000,
		},
		{"black checkmated", "fen 7k/6Q1/6K1/8/8/8/8/8 b - - 0 1", nil, 30000},
		{"white checkmated", "fen 8/8/8/8/8/6k1/6q1/7K w - - 0 1", nil, -30000},
		{"stalemate", "fen 7k/5Q2/6K1/8/8/8/8/8 b - - 0 1", nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pos := testutils.ParsePosition(t, tc.position)
			before := pos
			result, err := e.FindBestMovesFromPosition(&pos, 2)
			if err != nil {
				t.Fatal(err)
			}
			if pos != before {
				t.Error("search changed the original position")
			}
			if result.Eval != tc.wantScore {
				t.Errorf("score = %v, want %v", result.Eval, tc.wantScore)
			}
			if tc.wantMove == nil {
				if len(result.Moves) != 0 {
					t.Errorf("unexpected moves in terminal position: %v", result.Moves)
				}
			} else if len(result.Moves) != 1 || result.Moves[0] != *tc.wantMove {
				t.Errorf("moves = %v, want only %v", result.Moves, *tc.wantMove)
			}
		})
	}
}

// At depth zero, quiescence should still account for an undefended queen.
func TestQuiescenceSearch(t *testing.T) {
	e, err := engine.NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	generator, err := movegen.NewMoveGenerator()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, before, after string
	}{
		{"white captures", "fen 7k/8/8/3q4/4P3/8/8/7K w - - 0 1", "fen 7k/8/8/3P4/8/8/8/7K b - - 0 1"},
		{"black captures", "fen 7k/8/8/4p3/3Q4/8/8/7K b - - 0 1", "fen 7k/8/8/8/3p4/8/8/7K w - - 0 2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pos := testutils.ParsePosition(t, tc.before)
			after := testutils.ParsePosition(t, tc.after)
			want, err := eval.EvaluatePosition(&generator, &after)
			if err != nil {
				t.Fatal(err)
			}
			got, err := e.FindBestMovesFromPosition(&pos, 0)
			if err != nil {
				t.Fatal(err)
			}
			if got.Eval != want {
				t.Errorf("quiescence score = %v, want %v after capture", got.Eval, want)
			}
		})
	}
}
