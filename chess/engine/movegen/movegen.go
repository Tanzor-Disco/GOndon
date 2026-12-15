package movegen

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/attacks"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/legal"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/pseudo"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/position"
)

type MoveGenerator struct {
	attacks attacks.AttacksGenerator
}

func NewMoveGenerator() (MoveGenerator, error) {
	attacksGenerator, err := attacks.NewAttacksGenerator()
	if err != nil {
		return MoveGenerator{}, fmt.Errorf("NewMoveGenerator: %w", err)
	}
	return MoveGenerator{
		attacks: attacksGenerator,
	}, nil
}

func (m *MoveGenerator) GenerateMovesFromPosition(position *positionmodel.Position) ([]board.Move, error) {
	attackCandidates, err := m.attacks.GenerateAttacksFromPosition(position)
	if err != nil {
		return []board.Move{}, fmt.Errorf("GenerateMovesFromPosition: %w", err)
	}
	enemyAttackMask, err := m.attacks.GenerateEnemyAttacksMaskFromPosition(position)
	if err != nil {
		return []board.Move{}, fmt.Errorf("GenerateMovesFromPosition: %w", err)
	}
	pseudoMoves, err := pseudo.GetPseudoLegalMovesFromAttacks(position, enemyAttackMask, attackCandidates)
	if err != nil {
		return []board.Move{}, fmt.Errorf("GenerateMovesFromPosition: %w", err)
	}

	legalMoves, err := legal.GetLegalMovesFromPseudoLegal(pseudoMoves, position, &m.attacks)
	if err != nil {
		return []board.Move{}, fmt.Errorf("GenerateMovesFromPosition: %w", err)
	}

	return legalMoves, nil
}

func (g *MoveGenerator) GenerateEnemyAttacksMaskFromPosition(position *positionmodel.Position) (board.BitBoard, error) {
	enemy, err := g.attacks.GenerateEnemyAttacksMaskFromPosition(position)
	if err != nil {
		return 0, fmt.Errorf("GenerateEnemyAttacksMaskFromPosition: %w", err)
	}
	return enemy, nil
}
