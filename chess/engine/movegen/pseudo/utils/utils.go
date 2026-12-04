package utils

import (
	"github.com/tanzor-disco/gondon/chess/board"
)

func GetPseudoLegalMovesFromSquareAndBitboard(from board.Square, pseudo board.BitBoard) ([]board.Move, error) {
	toSquares := pseudo.GetOccupiedSquares()
	moves := make([]board.Move, 0, len(toSquares))
	for _, to := range toSquares {
		move := board.NewMove(from, to, nil)
		moves = append(moves, move)
	}
	return moves, nil
}
