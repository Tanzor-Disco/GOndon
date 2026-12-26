package parser_test

import (
	"reflect"
	"testing"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/uci/input/parser"
)

func TestParseCommand(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  parser.Command
	}{
		{"uci", parser.UCICommand{}},
		{"  isready\t", parser.IsReadyCommand{}},
		{"ucinewgame", parser.NewGameCommand{}},
		{"debug on", parser.DebugOnCommand{}},
		{"go", parser.GoCommand{}},
		{"go depth 3", parser.GoCommand{Depth: new(3)}},
		{"go btime 200 wtime 100 winc 0 binc 2 movestogo 15 movetime 50", parser.GoCommand{
			Wtime: new(100), Btime: new(200), Winc: new(0), Binc: new(2),
			MovesToGo: new(15), MoveTime: new(50),
		}},
		{"position startpos moves e2e4 e7e5", parser.PositionCommand{Position: parser.Position{
			FEN: parser.FEN{
				PiecePlacement: "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR",
				ActiveColor:    board.White, FullmoveNumber: 1,
				Castling: parser.CastlingRights{WhiteKingside: true, WhiteQueenside: true, BlackKingside: true, BlackQueenside: true},
			},
			Moves: []board.Move{{From: board.E2, To: board.E4}, {From: board.E7, To: board.E5}},
		}}},
		{"position fen r3k3/8/8/8/3pP3/8/8/4K2R b Kq e3 0 19 moves d4e3", parser.PositionCommand{Position: parser.Position{
			FEN: parser.FEN{
				PiecePlacement: "r3k3/8/8/8/3pP3/8/8/4K2R",
				ActiveColor:    board.Black, Castling: parser.CastlingRights{WhiteKingside: true, BlackQueenside: true},
				EnPassant: new(board.E3), FullmoveNumber: 19,
			},
			Moves: []board.Move{{From: board.D4, To: board.E3}},
		}}},
		{"position fen 7k/P7/8/8/8/8/8/7K w - - 12 42 moves a7a8n", parser.PositionCommand{Position: parser.Position{
			FEN:   parser.FEN{PiecePlacement: "7k/P7/8/8/8/8/8/7K", ActiveColor: board.White, HalfmoveClock: 12, FullmoveNumber: 42},
			Moves: []board.Move{{From: board.A7, To: board.A8, Promotion: new(board.Knight)}},
		}}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parser.ParseCommand(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ParseCommand(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseCommandRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{
		"  ", "unknown", "go depth", "go depth -1", "go wtime abc", "go depth 2 unknown",
		"position", "position other", "position startpos e2e4", "position startpos moves e2",
		"position startpos moves i2e4", "position startpos moves e2e4 e7e9",
		"position startpos moves e7e8k", "position fen 8/8/8/8/8/8/8/8 w - - 0",
		"position fen 7k/8/8/8/8/8/8/K7 x - - 0 1",
		"position fen 7k/8/8/8/8/8/8/K7 w X - 0 1",
		"position fen 7k/8/8/8/8/8/8/K7 w - z9 0 1",
		"position fen 7k/8/8/8/8/8/8/K7 w - - -1 1",
		"position fen 7k/8/8/8/8/8/8/K7 w - - 0 bad",
		"position fen 7k/8/8/8/8/8/8/K7 w - - 0 1 a1b1",
	} {
		t.Run(input, func(t *testing.T) {
			if got, err := parser.ParseCommand(input); err == nil {
				t.Errorf("ParseCommand(%q) = %#v, want error", input, got)
			}
		})
	}
}
