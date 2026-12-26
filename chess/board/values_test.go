package board_test

import (
	"testing"

	"github.com/tanzor-disco/gondon/chess/board"
)

func TestIsValidSquare(t *testing.T) {
	for value := 0; value <= 255; value++ {
		if got, want := board.IsValidSquare(board.Square(value)), value < 64; got != want {
			t.Errorf("IsValidSquare(%d) = %v, want %v", value, got, want)
		}
	}
}

func TestIsValidPieceType(t *testing.T) {
	for value := 0; value <= 255; value++ {
		if got, want := board.IsValidPieceType(board.PieceType(value)), value < 6; got != want {
			t.Errorf("IsValidPieceType(%d) = %v, want %v", value, got, want)
		}
	}
}

func TestIsValidColor(t *testing.T) {
	for value := 0; value <= 255; value++ {
		if got, want := board.IsValidColor(board.SideColor(value)), value < 2; got != want {
			t.Errorf("IsValidColor(%d) = %v, want %v", value, got, want)
		}
	}
}

func TestRuneToPiece(t *testing.T) {
	want := map[rune]board.PieceType{
		'p': board.Pawn, 'n': board.Knight, 'b': board.Bishop,
		'r': board.Rook, 'q': board.Queen, 'k': board.King,
	}
	if len(board.RuneToPiece) != len(want) {
		t.Fatalf("RuneToPiece has %d entries, want %d", len(board.RuneToPiece), len(want))
	}
	for symbol, piece := range want {
		if got, ok := board.RuneToPiece[symbol]; !ok || got != piece {
			t.Errorf("RuneToPiece[%q] = (%v, %v), want (%v, true)", symbol, got, ok, piece)
		}
	}
}

func TestNewMove(t *testing.T) {
	queen := board.Queen
	for _, promotion := range []*board.PieceType{nil, &queen} {
		got := board.NewMove(board.E7, board.E8, promotion)
		want := board.Move{From: board.E7, To: board.E8, Promotion: promotion}
		if got != want {
			t.Errorf("NewMove = %+v, want %+v", got, want)
		}
	}
}

func TestIsValidMove(t *testing.T) {
	queen, noPiece, invalidPiece := board.Queen, board.NoPiece, board.PieceType(255)
	tests := []struct {
		name string
		move board.Move
		want bool
	}{
		{"quiet", board.Move{From: board.E2, To: board.E4}, true},
		{"board edges", board.Move{From: board.A1, To: board.H8}, true},
		{"promotion", board.Move{From: board.E7, To: board.E8, Promotion: &queen}, true},
		{"empty source sentinel", board.Move{From: board.EmptySquare, To: board.E4}, false},
		{"invalid source", board.Move{From: 255, To: board.E4}, false},
		{"empty target sentinel", board.Move{From: board.E2, To: board.EmptySquare}, false},
		{"invalid target", board.Move{From: board.E2, To: 255}, false},
		{"no piece promotion", board.Move{From: board.E7, To: board.E8, Promotion: &noPiece}, false},
		{"invalid promotion", board.Move{From: board.E7, To: board.E8, Promotion: &invalidPiece}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := board.IsValidMove(tt.move); got != tt.want {
				t.Errorf("IsValidMove(%+v) = %v, want %v", tt.move, got, tt.want)
			}
		})
	}
}

func TestSquareCoordinates(t *testing.T) {
	for rank := range 8 {
		for file := range 8 {
			square, err := board.GetSquareFromRankAndFile(rank, file)
			if err != nil {
				t.Fatal(err)
			}
			name := string([]byte{byte('a' + file), byte('1' + rank)})
			if got := board.SquareToString[square]; got != name {
				t.Errorf("square at (%d, %d) = %q, want %q", rank, file, got, name)
			}
			r, f, err := board.GetRankAndFileFromSquare(square)
			if err != nil || r != rank || f != file {
				t.Errorf("coordinates of %s = (%d, %d, %v), want (%d, %d, nil)", name, r, f, err, rank, file)
			}
		}
	}
	for _, pair := range [][2]int{{-1, 0}, {8, 0}, {0, -1}, {0, 8}} {
		if _, err := board.GetSquareFromRankAndFile(pair[0], pair[1]); err == nil {
			t.Errorf("accepted invalid coordinates %v", pair)
		}
	}
	if _, _, err := board.GetRankAndFileFromSquare(board.EmptySquare); err == nil {
		t.Error("accepted empty square")
	}
}
