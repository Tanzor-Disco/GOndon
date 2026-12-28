package hashing

import (
	"math/rand"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/utils/models/builderposition"
)

type PositionHash uint64

type PositionHasher struct {
	piecesHashKeys     [64][6][2]uint64
	enPassantFileKeys  [8]uint64
	castlingRightsKeys [16]uint64
	activeColorKeys    [2]uint64
}

func NewPositionHasher() PositionHasher {
	piecesHashKeys := createPiecesHashKeys()
	enPassantFileKeys := createEnPassantHashKeys()
	castlingRightsKeys := createCastlingRightsKeys()
	activeColorKeys := createActiveColorKeys()
	return PositionHasher{
		piecesHashKeys:     piecesHashKeys,
		enPassantFileKeys:  enPassantFileKeys,
		castlingRightsKeys: castlingRightsKeys,
		activeColorKeys:    activeColorKeys,
	}
}

func createPiecesHashKeys() [64][6][2]uint64 {
	var hashKeys [64][6][2]uint64
	for squareIdx := range hashKeys {
		for pieceIdx := range hashKeys[squareIdx] {
			for colorIdx := range hashKeys[squareIdx][pieceIdx] {
				hashKeys[squareIdx][pieceIdx][colorIdx] = rand.Uint64()
			}
		}
	}
	return hashKeys
}

func createEnPassantHashKeys() [8]uint64 {
	var keys [8]uint64
	for keyIdx := range keys {
		keys[keyIdx] = rand.Uint64()
	}
	return keys
}

func createCastlingRightsKeys() [16]uint64 {
	var keys [16]uint64
	for keyIdx := range keys {
		keys[keyIdx] = rand.Uint64()
	}
	return keys
}

func createActiveColorKeys() [2]uint64 {
	var keys [2]uint64
	for keyIdx := range keys {
		keys[keyIdx] = rand.Uint64()
	}
	return keys
}

func (h *PositionHasher) processPiece(
	pieceBitBoard board.BitBoard,
	color board.SideColor,
	piece board.PieceType,
	hash uint64) uint64 {

	squares := pieceBitBoard.GetOccupiedSquares()
	for _, square := range squares {
		hash ^= h.piecesHashKeys[square][piece][color]
	}
	return hash
}

func (h *PositionHasher) processPieces(
	position *builderposition.Position,
	hash uint64) uint64 {
	for color, side := range position.Board.Sides {
		color := board.SideColor(color)
		for piece, pieceBitBoard := range side.Pieces {
			piece := board.PieceType(piece)
			hash = h.processPiece(pieceBitBoard, color, piece, hash)
		}
	}
	return hash
}

func (h *PositionHasher) processEnPassant(
	position *builderposition.Position,
	hash uint64) uint64 {

	if position.EnPassant == nil {
		return hash
	}
	enPassantFile := *position.EnPassant % 8
	hash ^= h.enPassantFileKeys[enPassantFile]
	return hash
}

func (h *PositionHasher) processCastlingRights(
	position *builderposition.Position,
	hash uint64) uint64 {
	castlingValues := [4]uint64{
		0b0001,
		0b0010,
		0b0100,
		0b1000,
	}

	var key uint64

	for rightIdx, rightAvailable := range position.Castling {
		if rightAvailable {
			key += castlingValues[rightIdx]
		}
	}
	hash ^= h.castlingRightsKeys[key]
	return hash
}

func (h *PositionHasher) GetPositionHash(position *builderposition.Position) PositionHash {
	// TODO: remove unnecessary allocs
	var hash uint64

	hash = h.processPieces(position, hash)
	hash = h.processCastlingRights(position, hash)
	hash = h.processEnPassant(position, hash)
	hash ^= h.activeColorKeys[position.ActiveColor]
	return PositionHash(hash)
}
