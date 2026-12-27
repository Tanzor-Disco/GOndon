package parserposition

import(
	"github.com/tanzor-disco/gondon/chess/board"
)

type CastlingRightsType uint8
const(
	WhiteKingside  uint8 = iota
	WhiteQueenside 
	BlackKingside  
	BlackQueenside
)

type FEN struct {
	PiecePlacement string
	ActiveColor    board.SideColor
	Castling       [4]bool
	EnPassant      *board.Square
	HalfmoveClock  uint8
	FullmoveNumber uint16
}

type Position struct {
	FEN   FEN
	Moves []board.Move
}

