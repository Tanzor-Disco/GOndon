package material

import (
	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/utils/constants/piecevalues"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"
)

func evaluatePiece(piece board.PieceType, pieceBitBoard board.BitBoard) int {
	amount := pieceBitBoard.GetPiecesAmount()
	cost := piecevalues.Pieces[piece]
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
	whiteMaterial := evaluateSideMaterial(position.Board.Sides[board.White])
	blackMaterial := evaluateSideMaterial(position.Board.Sides[board.Black])
	diff := whiteMaterial - blackMaterial
	return diff
}
