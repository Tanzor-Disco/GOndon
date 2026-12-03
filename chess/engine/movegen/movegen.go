package movegen

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/builder"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/attacks"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/pseudo"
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

func (m *MoveGenerator) GenerateMovesFromPosition(position *builder.Position) ([]board.Move, error) {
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

	// TODO: delete and replace with check check and then return the fitting moves
	return pseudoMoves, nil
}
