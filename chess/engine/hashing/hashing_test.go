package hashing_test

import (
	"github.com/tanzor-disco/gondon/chess/engine/hashing"
	testposition "github.com/tanzor-disco/gondon/testutils/position"
	"testing"
)

type testState struct {
	hasher hashing.PositionHasher
}

func newTestState() testState {
	hasher := hashing.NewPositionHasher()
	return testState{
		hasher: hasher,
	}
}

func TestHashSamePosition(t *testing.T) {
	testState := newTestState()
	tests := []string{
		"4k3/8/8/8/8/8/4P3/4K3 w - - 0 1",
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
		"4k3/8/8/8/8/8/8/4K3 b - - 0 1",
		"4k3/8/8/8/8/8/8/R3K2R w KQ - 0 1",
		"4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 2",
		"k3r3/8/8/3pP3/8/8/8/4K3 w - d6 0 2",
	}
	for _, test := range tests {
		position := testposition.CreatePositionFromFen(t, test)
		firstHash := testState.hasher.GetPositionHash(position)
		secondHash := testState.hasher.GetPositionHash(position)
		if firstHash != secondHash {
			t.Errorf("TestHashSamePosition: hashes don't match\nfen:%s\n", test)
		}
	}
}

func TestHashDifferentPositions(t *testing.T) {
	testState := newTestState()
	tests := []struct {
		name   string
		first  string
		second string
	}{
		{
			name:   "different square",
			first:  "4k3/8/8/8/8/8/4P3/4K3 w - - 0 1",
			second: "4k3/8/8/8/8/4P3/8/4K3 w - - 0 1",
		},
		{
			name:   "different piece type",
			first:  "4k3/8/8/8/8/8/4N3/4K3 w - - 0 1",
			second: "4k3/8/8/8/8/8/4B3/4K3 w - - 0 1",
		},
		{
			name:   "different piece color",
			first:  "4k3/8/8/8/4P3/8/8/4K3 w - - 0 1",
			second: "4k3/8/8/8/4p3/8/8/4K3 w - - 0 1",
		},
		{
			name:   "different piece count",
			first:  "4k3/8/8/8/8/8/4P3/4K3 w - - 0 1",
			second: "4k3/8/8/8/8/8/3PP3/4K3 w - - 0 1",
		},
		{
			name:   "different active color",
			first:  "4k3/8/8/8/8/8/4P3/4K3 w - - 0 1",
			second: "4k3/8/8/8/8/8/4P3/4K3 b - - 0 1",
		},
		{
			name:   "different castling rights",
			first:  "4k3/8/8/8/8/8/8/R3K2R w KQ - 0 1",
			second: "4k3/8/8/8/8/8/8/R3K2R w K - 0 1",
		},
		{
			name:   "different en passant",
			first:  "4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 2",
			second: "4k3/8/8/3pP3/8/8/8/4K3 w - - 0 2",
		},
	}

	for _, test := range tests {
		firstPosition := testposition.CreatePositionFromFen(t, test.first)
		secondPosition := testposition.CreatePositionFromFen(t, test.second)
		firstHash := testState.hasher.GetPositionHash(firstPosition)
		secondHash := testState.hasher.GetPositionHash(secondPosition)
		if firstHash == secondHash {
			t.Errorf("TestHashDifferentPositions: %s: hashes match\n", test.name)
		}
	}
}
