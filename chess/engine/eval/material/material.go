package material

import (
	"github.com/tanzor-disco/gondon/chess/board"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/position"
)

const (
	pawnValue   = 100
	knightValue = 320
	bishopValue = 330
	rookValue   = 500
	queenValue  = 900
	kingValue   = 0
)

var pieceValues = [6]int{pawnValue, knightValue, bishopValue, rookValue, queenValue, kingValue}

func evaluatePiece(piece board.PieceType, pieceBitBoard board.BitBoard) int {
	amount := pieceBitBoard.GetPiecesAmount()
	cost := pieceValues[piece]
	return amount * cost
}

func evaluateSideMaterial(side board.Side) int {
	var total int
	for piece, pieceBitBoard := range side.Pieces {
		pieceCost := evaluatePiece(board.PieceType(piece), pieceBitBoard)
		total += pieceCost
	}
	return total
}

func EvaluateMaterialDifference(position *positionmodel.Position) int {
	whiteMaterial := evaluateSideMaterial(position.Board.White)
	blackMaterial := evaluateSideMaterial(position.Board.Black)
	diff := whiteMaterial - blackMaterial
	return diff
}
