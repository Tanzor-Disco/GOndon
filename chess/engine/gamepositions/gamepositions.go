package gamepositions

import (
	"github.com/tanzor-disco/gondon/chess/engine/hashing"
	"github.com/tanzor-disco/gondon/utils/models/builderposition"
)

type GamePositions struct {
	hasher  *hashing.PositionHasher
	history map[hashing.PositionHash]int
}

func NewGamePositions(hasher *hashing.PositionHasher) GamePositions {
	return GamePositions{
		hasher:  hasher,
		history: make(map[hashing.PositionHash]int),
	}
}

func (g *GamePositions) CountPosition(position *builderposition.Position) {
	hash := g.hasher.GetPositionHash(position)
	g.history[hash]++
}

func (g *GamePositions) GetPositionOccurenceAmount(position *builderposition.Position) int {
	hash := g.hasher.GetPositionHash(position)
	return g.history[hash]
}
