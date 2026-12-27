package movegen

import (
	"fmt"
	"github.com/tanzor-disco/gondon/chess/board"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"
)

func (g *MoveGenerator) GenerateEnemyAttacksMaskFromPosition(position *positionmodel.Position) (board.BitBoard, error) {
	enemy, err := g.attacks.GenerateEnemyAttacksMaskFromPosition(position)
	if err != nil {
		return 0, fmt.Errorf("GenerateEnemyAttacksMaskFromPosition: %w", err)
	}
	return enemy, nil
}
