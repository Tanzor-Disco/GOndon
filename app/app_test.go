package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tanzor-disco/gondon/app"
)

func TestUCISession(t *testing.T) {
	// Run reads stdin and the writer captures stdout when the app is created.
	dir := t.TempDir()
	input := filepath.Join(dir, "input")
	output := filepath.Join(dir, "output")
	commands := "uci\nisready\nposition startpos moves f2f3 e7e5 g2g4\ngo depth 2\nucinewgame\ngo depth 1\n"
	if err := os.WriteFile(input, []byte(commands), 0600); err != nil {
		t.Fatal(err)
	}
	in, err := os.Open(input)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.Create(output)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	stdin, stdout := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = in, out
	defer func() { os.Stdin, os.Stdout = stdin, stdout }()

	game, err := app.NewApp()
	if err != nil {
		t.Fatal(err)
	}
	// A new game must discard the previous position before the next search.
	if err := game.Run(); err == nil || !strings.Contains(err.Error(), "nil position") {
		t.Fatalf("go after ucinewgame: got %v, want missing position error", err)
	}
	got, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	want := "uciok\nreadyok\ninfo depth 2 score cp -30000 pv d8h4\nbestmove d8h4\n"
	if !strings.HasSuffix(string(got), want) {
		t.Errorf("session output = %q, want suffix %q", got, want)
	}
}
