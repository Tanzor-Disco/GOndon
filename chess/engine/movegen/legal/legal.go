package legal

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/attacks"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/position"
)

func getKingBitBoard(activeColor board.SideColor, chessboard board.Board) board.BitBoard {
	if activeColor == board.White {
		return chessboard.White.Pieces[board.King]
	}
	return chessboard.Black.Pieces[board.King]
}

func kingSafeAfterMove(
	// generates all attacks for a new board for every candidate
	// has asymptotic O(n*k); might be slow; might want to refactor later

	move board.Move,
	position *positionmodel.Position,
	generator *attacks.AttacksGenerator) (bool, error) {
	kingColor := position.ActiveColor
	newBoard := position.Board
	if err := newBoard.MakeMove(move); err != nil {
		return false, fmt.Errorf("notInstantCheckmate: %w", err)
	}

	newPosition := &positionmodel.Position{
		Board:       newBoard,
		ActiveColor: kingColor,
	}

	attacks, err := generator.GenerateEnemyAttacksMaskFromPosition(newPosition)
	if err != nil {
		return false, fmt.Errorf("notInstantCheckmate: %w", err)
	}

	kingBitBoard := getKingBitBoard(kingColor, newPosition.Board)

	return attacks&kingBitBoard == 0, nil
}

func GetLegalMovesFromPseudoLegal(
	pseudo []board.Move,
	position *positionmodel.Position,
	generator *attacks.AttacksGenerator) ([]board.Move, error) {

	var legal []board.Move

	for _, move := range pseudo {
		ok, err := kingSafeAfterMove(move, position, generator)
		if err != nil {
			return []board.Move{}, fmt.Errorf("GetLegalMovesFromPseudoLegal: %w", err)
		}
		if !ok {
			continue
		}
		legal = append(legal, move)
	}
	return legal, nil
}
