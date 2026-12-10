package board

import (
	"fmt"
	"math/bits"
)

// BitBoard uses a 64-bit unsigned integer to symbolize a chess board
// For a selected type of pieces
type BitBoard uint64

func (b *BitBoard) SetPiece(square Square) error {
	if !IsValidSquare(square) {
		return fmt.Errorf("SetPiece: square out of bounds")
	}

	// square is an uint8; its value corresponds to the bit shift
	*b |= BitBoard(1) << square
	return nil
}

func (b *BitBoard) HasPieceAtSquare(square Square) bool {
	// square is an uint8; its value corresponds to the bit shift
	if !IsValidSquare(square) {
		return false
	}
	pattern := BitBoard(1) << square
	return *b&pattern != 0
}

func (b *BitBoard) HasPieceAtIdx(idx int) (bool, error) {
	if idx > 63 || idx < 0 {
		return false, fmt.Errorf("checkIdx: index out of bounds")
	}

	return *b&(BitBoard(1)<<idx) != 0, nil
}

func (b *BitBoard) Remove(square Square) (BitBoard, error) {
	// square is an uint8; its value corresponds to the bit shift
	pattern := BitBoard(1) << square
	squareTaken := b.HasPieceAtSquare(square)
	if !squareTaken {
		return BitBoard(0), fmt.Errorf("Remove: the square isn't taken")
	}
	return *b &^ pattern, nil
}

func (b BitBoard) GetOccupiedSquares() []Square {
	// the value receiver is a copy, so clearing bits in b leaves the original bitboard unchanged
	var squares []Square
	for b != 0 {
		firstOccupiedIdx := bits.TrailingZeros64(uint64(b))
		squares = append(squares, Square(firstOccupiedIdx))
		b &^= 1 << firstOccupiedIdx
	}
	return squares
}

func (b BitBoard) GetPiecesAmount() int {
	var amount int
	for b != 0 {
		amount++
		firstOccupiedIdx := bits.TrailingZeros(uint(amount))
		b &^= 1 << firstOccupiedIdx
	}
	return amount
}
