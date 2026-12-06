package board

// Move is used to describe a chess move in UCI notation
// The start and end coordinates a described
// By a set of uint8 constants
// PieceType is a pointer to differentiate the empty state

type CastlingType uint8

const (
	CastleWhiteKingside CastlingType = iota
	CastleWhiteQueenside
	CastleBlackKingside
	CastleBlackQueenside
)

func isValidCastlingType(castling CastlingType) bool {
	return castling <= CastleBlackQueenside
}

type Move struct {
	From      Square
	To        Square
	Promotion *PieceType
	Castling  *CastlingType
}

func NewMove(from, to Square, promotion *PieceType, castling *CastlingType) Move {
	return Move{
		From:      from,
		To:        to,
		Promotion: promotion,
		Castling:  castling,
	}
}

func IsValidMove(move Move) bool {
	if !IsValidSquare(move.To) ||
		!IsValidSquare(move.From) ||
		(move.Promotion != nil && !IsValidPieceType(*move.Promotion)) ||
		(move.Castling != nil && !isValidCastlingType(*move.Castling)) {
		return false
	}
	return true
}
