package pseudo

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/builder"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/attacks"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/pseudo/king"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/pseudo/pawn"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/pseudo/utils"
)

func getPseudoLegalFromCandidate(
	candidate attacks.AttackCandidate,
	allies, enemies, enemyAttacks board.BitBoard,
	position *builder.Position) ([]board.Move, error) {

	occupied := allies | enemies
	legal := candidate.AttackMask &^ allies
	var moves []board.Move
	switch candidate.Piece {
	case board.Pawn:
		var err error
		moves, err = pawn.GetPseudoLegalMovesFromPawnCandidate(candidate, legal, enemies, occupied, position)
		if err != nil {
			return []board.Move{}, fmt.Errorf("getPseudoLegalFromCandidate: %w", err)
		}
	case board.King:
		var err error
		moves, err = king.GetPseudoLegalMovesFromKingCandidate(candidate, legal, occupied, enemyAttacks, position)
		if err != nil {
			return []board.Move{}, fmt.Errorf("getPseudoLegalFromCandidate: %w", err)
		}
	default:
		var err error
		moves, err = utils.GetPseudoLegalMovesFromSquareAndBitboard(candidate.From, legal)
		if err != nil {
			return []board.Move{}, fmt.Errorf("getPseudoLegalFromCandidate: %w", err)
		}
	}
	return moves, nil
}

func getAlliesAndEnemiesFromPosition(position *builder.Position) (board.BitBoard, board.BitBoard) {
	if position.ActiveColor == board.White {
		return position.Board.White.GetOccupied(), position.Board.Black.GetOccupied()
	}
	return position.Board.Black.GetOccupied(), position.Board.White.GetOccupied()
}

func GetPseudoLegalMovesFromAttacks(
	position *builder.Position,
	enemyAttacks board.BitBoard,
	candidates []attacks.AttackCandidate) ([]board.Move, error) {

	allies, enemies := getAlliesAndEnemiesFromPosition(position)

	var moves []board.Move
	for _, candidate := range candidates {
		candidateMoves, err := getPseudoLegalFromCandidate(candidate, allies, enemies, enemyAttacks, position)
		if err != nil {
			return []board.Move{}, fmt.Errorf("GetPseudoLegalMovesFromAttacks: %w", err)
		}
		moves = append(moves, candidateMoves...)
	}
	return moves, nil
}
