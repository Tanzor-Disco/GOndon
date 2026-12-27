package builder

import (
	"fmt"
	chessboard "github.com/tanzor-disco/gondon/chess/board"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"
	parserposition "github.com/tanzor-disco/gondon/utils/models/parserposition"
	"slices"
	"strings"
	"unicode"
)

func buildElement(el rune, board *chessboard.Board, pieceIdx *chessboard.Square) error {
	if el >= '1' && el <= '8' {
		num := int(el - '0')
		*pieceIdx += chessboard.Square(num)
		return nil
	}

	var color chessboard.SideColor
	if unicode.IsUpper(el) {
		color = chessboard.White
	} else {
		color = chessboard.Black
	}

	lower := unicode.ToLower(el)
	pieceType, ok := chessboard.RuneToPiece[lower]
	if !ok {
		return fmt.Errorf("buildElement: invalid piece type: %q", el)
	}

	if err := board.AddPiece(*pieceIdx, pieceType, color); err != nil {
		return fmt.Errorf("buildElement: %w", err)
	}
	*pieceIdx++
	return nil
}

func buildPieces(placement string, moves []chessboard.Move, position *positionmodel.Position) error {
	// FEN start from rank 8; from A to H
	var pieceIdx chessboard.Square
	parts := strings.Split(placement, "/")
	for _, part := range slices.Backward(parts) {
		for _, el := range part {
			if err := buildElement(el, &position.Board, &pieceIdx); err != nil {
				return fmt.Errorf("buildPieces: %w", err)
			}
		}
	}

	for _, move := range moves {
		if move.From == chessboard.E8 && move.To == chessboard.G8 {
		}

		if err := position.MakeMove(move); err != nil {
			return fmt.Errorf("buildPieces: %w", err)
		}
	}
	return nil
}

func BuildPosition(parserPosition parserposition.Position) (positionmodel.Position, error) {
	var board chessboard.Board
	board.Sides[chessboard.Black].Color = chessboard.Black

	position := positionmodel.Position{
		Board:          board,
		ActiveColor:    parserPosition.FEN.ActiveColor,
		Castling:       parserPosition.FEN.Castling,
		EnPassant:      parserPosition.FEN.EnPassant,
		HalfmoveClock:  parserPosition.FEN.HalfmoveClock,
		FullmoveNumber: parserPosition.FEN.FullmoveNumber,
	}

	if err := buildPieces(parserPosition.FEN.PiecePlacement, parserPosition.Moves, &position); err != nil {
		return positionmodel.Position{}, fmt.Errorf("BuildPosition: %w", err)
	}
	return position, nil
}
