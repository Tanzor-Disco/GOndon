package builder_test

import (
	"reflect"
	"testing"

	"github.com/tanzor-disco/gondon/chess/builder"
	"github.com/tanzor-disco/gondon/testutils"
	"github.com/tanzor-disco/gondon/uci/input/parser"
)

func TestBuildPositionReplaysMoves(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
	}{
		{
			"opening with castling",
			"startpos moves e2e4 e7e5 g1f3 b8c6 f1c4 g8f6 e1g1",
			"fen r1bqkb1r/pppp1ppp/2n2n2/4p3/2B1P3/5N2/PPPP1PPP/RNBQ1RK1 b kq - 5 4",
		},
		{
			"en passant from FEN",
			"fen 7k/8/8/8/3pP3/8/8/7K b - e3 0 19 moves d4e3",
			"fen 7k/8/8/8/8/4p3/8/7K w - - 0 20",
		},
		{
			"underpromotion with capture",
			"fen 1r5k/P7/8/8/8/8/8/7K w - - 0 1 moves a7b8r",
			"fen 1R5k/8/8/8/8/8/8/7K b - - 0 1",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := testutils.ParsePosition(t, tc.input)
			want := testutils.ParsePosition(t, tc.want)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("replayed position = %+v, want %+v", got, want)
			}
		})
	}
}

func TestBuildPositionRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{
		"position fen 7k/8/8/8/8/8/8/X6K w - - 0 1",
		"position startpos moves e2e4 e2e3",
		"position startpos moves b1d2",
	} {
		t.Run(input, func(t *testing.T) {
			cmd, err := parser.ParseCommand(input)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := builder.BuildPosition(cmd.(parser.PositionCommand).Position); err == nil {
				t.Errorf("BuildPosition accepted %q", input)
			}
		})
	}
}
