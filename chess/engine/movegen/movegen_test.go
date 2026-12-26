package movegen_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine/movegen"
	"github.com/tanzor-disco/gondon/testutils"
)

func moveNotation(t *testing.T, move board.Move) string {
	t.Helper()
	squareName := func(square board.Square) string {
		t.Helper()
		rank, file, err := board.GetRankAndFileFromSquare(square)
		if err != nil {
			t.Fatal(err)
		}
		return string([]byte{byte('a' + file), byte('1' + rank)})
	}
	name := squareName(move.From) + squareName(move.To)
	if move.Promotion != nil {
		suffix, ok := map[board.PieceType]string{
			board.Queen: "q", board.Rook: "r", board.Bishop: "b", board.Knight: "n",
		}[*move.Promotion]
		if !ok {
			t.Fatalf("%s has invalid promotion piece %v", name, *move.Promotion)
		}
		name += suffix
	}
	return name
}

func TestGenerateLegalMoves(t *testing.T) {
	generator, err := movegen.NewMoveGenerator()
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, position, from, want string
	}{
		{
			name:     "initial white position",
			position: "startpos",
			want: "a2a3 a2a4 b2b3 b2b4 c2c3 c2c4 d2d3 d2d4 e2e3 e2e4 " +
				"f2f3 f2f4 g2g3 g2g4 h2h3 h2h4 b1a3 b1c3 g1f3 g1h3",
		},
		{
			name:     "black replies to e4",
			position: "fen rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1",
			want: "a7a6 a7a5 b7b6 b7b5 c7c6 c7c5 d7d6 d7d5 e7e6 e7e5 " +
				"f7f6 f7f5 g7g6 g7g5 h7h6 h7h5 b8a6 b8c6 g8f6 g8h6",
		},
		{
			name:     "pinned rook stays on the line or captures the attacker",
			position: "fen k3r3/8/8/8/8/8/4R3/4K3 w - - 0 1",
			from:     "e2",
			want:     "e2e3 e2e4 e2e5 e2e6 e2e7 e2e8",
		},
		{
			name:     "double check allows only king moves",
			position: "fen k3r3/8/8/8/1b6/8/8/R3K3 w - - 0 1",
			want:     "e1d1 e1f1 e1f2",
		},
		{
			name:     "checkmate",
			position: "fen 7k/6Q1/6K1/8/8/8/8/8 b - - 0 1",
		},
		{
			name:     "stalemate",
			position: "fen 7k/5Q2/6K1/8/8/8/8/8 b - - 0 1",
		},
		{
			name:     "all promotions on advance and capture",
			position: "fen 1r5k/P7/8/8/8/8/8/7K w - - 0 1",
			from:     "a7",
			want:     "a7a8q a7a8r a7a8b a7a8n a7b8q a7b8r a7b8b a7b8n",
		},
		{
			name:     "blocked pawn can capture but cannot advance",
			position: "fen 7k/8/8/8/8/3np3/4P3/7K w - - 0 1",
			from:     "e2",
			want:     "e2d3",
		},
		{
			name:     "black can castle on either side",
			position: "fen r3k2r/8/8/8/8/8/8/4K3 b kq - 0 1",
			from:     "e8",
			want:     "e8c8 e8d8 e8f8 e8g8 e8d7 e8e7 e8f7",
		},
		{
			name:     "white cannot castle through an attacked square",
			position: "fen k4r2/8/8/8/8/8/8/R3K2R w KQ - 0 1",
			from:     "e1",
			want:     "e1c1 e1d1 e1d2 e1e2",
		},
		{
			name:     "en passant available",
			position: "fen 7k/8/8/3pP3/8/8/8/7K w - d6 0 2",
			from:     "e5",
			want:     "e5d6 e5e6",
		},
		{
			name:     "en passant would expose king to rook",
			position: "fen 7k/8/8/r4pPK/8/8/8/8 w - f6 0 2",
			from:     "g5",
			want:     "g5g6",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pos := testutils.ParsePosition(t, tc.position)
			moves, err := generator.GenerateMovesFromPosition(&pos)
			if err != nil {
				t.Fatal(err)
			}
			assertMoves(t, moves, tc.from, tc.want)
		})
	}
}

func assertMoves(t *testing.T, moves []board.Move, from, expected string) {
	t.Helper()
	var got []string
	for _, move := range moves {
		name := moveNotation(t, move)
		if strings.HasPrefix(name, from) {
			got = append(got, name)
		}
	}
	want := strings.Fields(expected)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("moves = %v, want %v", got, want)
	}
}

func TestGenerateActiveMoves(t *testing.T) {
	generator, err := movegen.NewMoveGenerator()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, position, want string
	}{
		{"quiet opening", "startpos", ""},
		{"ordinary capture and en passant", "fen 7k/8/5n2/3pP3/8/8/8/7K w - d6 0 2", "e5d6 e5f6"},
		{"pinned pawn cannot capture en passant", "fen 7k/8/8/r4pPK/8/8/8/8 w - f6 0 2", ""},
		{"black captures en passant", "fen 7k/8/8/8/3pP3/8/8/7K b - e3 0 2", "d4e3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pos := testutils.ParsePosition(t, tc.position)
			moves, err := generator.GenerateActiveMovesFromPosition(&pos)
			if err != nil {
				t.Fatal(err)
			}
			assertMoves(t, moves, "", tc.want)
		})
	}
}
