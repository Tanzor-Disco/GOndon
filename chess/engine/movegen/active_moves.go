package movegen

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/board"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"
)

func isCapture(position *positionmodel.Position, move board.Move) bool {
	toPiece, _ := position.Board.PieceAt(move.To)
	return toPiece != board.NoPiece
}

func (m *MoveGenerator) isCheck(position *positionmodel.Position, move board.Move) (bool, error) {
	// MakeMoveWithCopy switches side; enemy attacks are the attacks of the initial side
	newPosition, err := position.MakeMoveWithCopy(move)
	if err != nil {
		return false, fmt.Errorf("isCheck: %w", err)
	}

	enemyAttacks, err := m.GenerateEnemyAttacksMaskFromPosition(&newPosition)
	if err != nil {
		return false, fmt.Errorf("isCheck: %w", err)
	}

	return newPosition.Board.Sides[newPosition.ActiveColor].Pieces[board.King]&enemyAttacks != 0, nil
}

func isEnPassant(
	position *positionmodel.Position,
	move board.Move) bool {

	if position.EnPassant == nil {
		return false
	}
	piece, _ := position.Board.PieceAt(move.From)
	if move.To == *position.EnPassant && piece == board.Pawn {
		return true
	}
	return false
}

func (m *MoveGenerator) isActive(position *positionmodel.Position, move board.Move) (bool, error) {
	// isCheck,err := m.isCheck(position,move)
	// if err != nil{
	// 	return false,fmt.Errorf("isActive: %w",err)
	// }
	if isCapture(position, move) || isEnPassant(position, move) {
		return true, nil
	}
	return false, nil
}

func (m *MoveGenerator) filterActiveMoves(
	position *positionmodel.Position,
	moves []board.Move) ([]board.Move, error) {
	var activeMoves []board.Move

	for _, move := range moves {
		isActive, err := m.isActive(position, move)
		if err != nil {
			return []board.Move{}, fmt.Errorf("filterActiveMoves: %w", err)
		}

		if isActive {
			activeMoves = append(activeMoves, move)
		}
	}
	return activeMoves, nil
}

func (m *MoveGenerator) GenerateActiveMovesFromPosition(position *positionmodel.Position) ([]board.Move, error) {
	moves, err := m.GenerateMovesFromPosition(position)
	if err != nil {
		return []board.Move{}, fmt.Errorf("GenerateMovesFromPosition: %w", err)
	}

	activeMoves, err := m.filterActiveMoves(position, moves)
	if err != nil {
		return []board.Move{}, fmt.Errorf("GenerateActiveMovesFromPosition: %w", err)
	}
	return activeMoves, nil
}
