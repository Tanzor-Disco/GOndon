package movegen_test

import (
	"testing"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine/movegen"
	"github.com/tanzor-disco/gondon/testutils"
	"github.com/tanzor-disco/gondon/utils/models/position"
)

func TestPositionAfterLegalMove(t *testing.T) {
	generator, err := movegen.NewMoveGenerator()
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, before, move, after string
	}{
		{
			name:   "white double pawn advance sets en passant and resets clock",
			before: "fen 7k/8/8/8/8/8/4P3/7K w - - 4 10",
			move:   "e2e4",
			after:  "fen 7k/8/8/8/4P3/8/8/7K b - e3 0 10",
		},
		{
			name:   "black double pawn advance sets en passant and increments fullmove",
			before: "fen 7k/3p4/8/8/8/8/8/7K b - - 4 10",
			move:   "d7d5",
			after:  "fen 7k/8/8/3p4/8/8/8/7K w - d6 0 11",
		},
		{
			name:   "quiet black move expires en passant and updates clocks",
			before: "fen 7k/8/8/8/4P3/8/8/7K b - e3 0 10",
			move:   "h8g8",
			after:  "fen 6k1/8/8/8/4P3/8/8/7K w - - 1 11",
		},
		{
			name:   "en passant removes the captured pawn",
			before: "fen 7k/8/8/3pP3/8/8/8/7K w - d6 0 10",
			move:   "e5d6",
			after:  "fen 7k/8/3P4/8/8/8/8/7K b - - 0 10",
		},
		{
			name:   "queenside castling moves both pieces and clears white rights",
			before: "fen r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 4 10",
			move:   "e1c1",
			after:  "fen r3k2r/8/8/8/8/8/8/2KR3R b kq - 5 10",
		},
		{
			name:   "rook capture on starting square clears both queenside rights",
			before: "fen r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 4 10",
			move:   "a1a8",
			after:  "fen R3k2r/8/8/8/8/8/8/4K2R b Kk - 0 10",
		},
		{
			name:   "black underpromotion on capture replaces the pawn",
			before: "fen 7k/8/8/8/8/8/p7/1R5K b - - 4 10",
			move:   "a2b1n",
			after:  "fen 7k/8/8/8/8/8/8/1n5K w - - 0 11",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := testutils.ParsePosition(t, tc.before)
			moves, err := generator.GenerateMovesFromPosition(&before)
			if err != nil {
				t.Fatal(err)
			}
			for _, move := range moves {
				if moveNotation(t, move) != tc.move {
					continue
				}
				after, err := before.MakeMoveWithCopy(move)
				if err != nil {
					t.Fatalf("apply %s: %v", tc.move, err)
				}
				want := testutils.ParsePosition(t, tc.after)
				t.Run("result", func(t *testing.T) {
					assertPosition(t, after, want)
				})
				t.Run("original", func(t *testing.T) {
					assertPosition(t, before, testutils.ParsePosition(t, tc.before))
				})
				t.Run("in place", func(t *testing.T) {
					if err := before.MakeMove(move); err != nil {
						t.Fatalf("apply %s: %v", tc.move, err)
					}
					assertPosition(t, before, want)
				})
				return
			}
			t.Fatalf("legal move %s missing", tc.move)
		})
	}
}

func assertPosition(t *testing.T, got, want position.Position) {
	t.Helper()
	for square := board.A1; square <= board.H8; square++ {
		gotPiece, gotColor := got.Board.PieceAt(square)
		wantPiece, wantColor := want.Board.PieceAt(square)
		if gotPiece != wantPiece || gotColor != wantColor {
			rank, file, _ := board.GetRankAndFileFromSquare(square)
			t.Errorf("square %c%d = (%v, %v), want (%v, %v)",
				'a'+file, rank+1, gotPiece, gotColor, wantPiece, wantColor)
		}
	}
	if got.ActiveColor != want.ActiveColor {
		t.Errorf("active color = %v, want %v", got.ActiveColor, want.ActiveColor)
	}
	if got.Castling != want.Castling {
		t.Errorf("castling rights = %+v, want %+v", got.Castling, want.Castling)
	}
	if got.HalfmoveClock != want.HalfmoveClock || got.FullmoveNumber != want.FullmoveNumber {
		t.Errorf("halfmove/fullmove = %d/%d, want %d/%d",
			got.HalfmoveClock, got.FullmoveNumber, want.HalfmoveClock, want.FullmoveNumber)
	}
	enPassantSquare := func(pos position.Position) board.Square {
		if pos.EnPassant == nil {
			return board.EmptySquare
		}
		return *pos.EnPassant
	}
	if gotSquare, wantSquare := enPassantSquare(got), enPassantSquare(want); gotSquare != wantSquare {
		t.Errorf("en passant square = %v, want %v", gotSquare, wantSquare)
	}
}
