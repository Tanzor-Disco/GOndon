package testengine_test

import (
	"testing"

	"github.com/tanzor-disco/gondon/testutils"
	"github.com/tanzor-disco/gondon/testutils/testengine"
)

func TestSearchOptimizationsPreserveScore(t *testing.T) {
	e, err := testengine.NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	pos := testutils.ParsePosition(t, "startpos moves e2e4 d7d5 e4d5")
	const depth = 2
	full := e.FindBestMoveFromPosition(&pos, depth, false, false)
	for _, tc := range []struct {
		name        string
		prune, sort bool
	}{
		{"pruning", true, false},
		{"ordering", false, true},
		{"pruning and ordering", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := e.FindBestMoveFromPosition(&pos, depth, tc.prune, tc.sort)
			if got.Eval != full.Eval {
				t.Errorf("score = %v, exhaustive search returned %v", got.Eval, full.Eval)
			}
		})
	}
}
