package attacks

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/attacks/bishop"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/attacks/king"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/attacks/knight"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/attacks/pawn"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/attacks/queen"
	"github.com/tanzor-disco/gondon/chess/engine/movegen/attacks/rook"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/position"
)

type AttacksGenerator struct {
	knightAttacks [64]board.BitBoard
	kingAttacks   [64]board.BitBoard
	pawnAttacks   [64][2]board.BitBoard
}

func NewAttacksGenerator() (AttacksGenerator, error) {
	knightAttacks, err := knight.GenerateAttacksForKnight()
	if err != nil {
		return AttacksGenerator{}, fmt.Errorf("NewAttacksGenerator: %w", err)
	}
	pawnAttacks, err := pawn.GenerateAttacksForPawn()
	if err != nil {
		return AttacksGenerator{}, fmt.Errorf("NewAttacksGenerator: %w", err)
	}
	kingAttacks, err := king.GenerateAttacksForKing()
	if err != nil {
		return AttacksGenerator{}, fmt.Errorf("NewAttacksGenerator: %w", err)
	}
	return AttacksGenerator{
		knightAttacks: knightAttacks,
		pawnAttacks:   pawnAttacks,
		kingAttacks:   kingAttacks,
	}, nil
}

type AttackCandidate struct {
	From       board.Square
	Piece      board.PieceType
	AttackMask board.BitBoard
}

func (a *AttacksGenerator) getAttacksFromPieceAndSquare(
	square board.Square,
	piece board.PieceType,
	color board.SideColor,
	occupied board.BitBoard) (board.BitBoard, error) {
	var attacks board.BitBoard
	switch piece {
	case board.Pawn:
		attacks = a.pawnAttacks[square][color]
	case board.King:
		attacks = a.kingAttacks[square]
	case board.Knight:
		attacks = a.knightAttacks[square]
	case board.Bishop:
		var err error
		attacks, err = bishop.GenerateAttacksForBishopFromSquare(occupied, square)
		if err != nil {
			return 0, fmt.Errorf("getAttacksBitBoardFromPieceAndSquare: %w", err)
		}
	case board.Rook:
		var err error
		attacks, err = rook.GenerateAttacksForRookFromSquare(occupied, square)
		if err != nil {
			return 0, fmt.Errorf("getAttacksBitBoardFromPieceAndSquare: %w", err)
		}
	case board.Queen:
		var err error
		attacks, err = queen.GenerateAttacksForQueenFromSquare(occupied, square)
		if err != nil {
			return 0, fmt.Errorf("getAttacksBitBoardFromPieceAndSquare: %w", err)
		}
	default:
		return 0, fmt.Errorf("getAttacksBitBoardFromPieceAndSquare: invalid piece type encountered")
	}
	return attacks, nil
}

func (a *AttacksGenerator) generateAttackCandidatesFromPieceAndSquare(
	piece board.PieceType,
	square board.Square,
	color board.SideColor,
	occupied board.BitBoard) (AttackCandidate, error) {
	attacks, err := a.getAttacksFromPieceAndSquare(square, piece, color, occupied)
	if err != nil {
		return AttackCandidate{}, fmt.Errorf("generateAttackCandidatesFromPieceAndSquare: %w", err)
	}

	candidate := AttackCandidate{
		From:       square,
		Piece:      piece,
		AttackMask: attacks,
	}
	return candidate, nil
}

func (a *AttacksGenerator) generateAttacksFromPiece(
	piece board.PieceType,
	pieceBitBoard board.BitBoard,
	color board.SideColor,
	occupied board.BitBoard) ([]AttackCandidate, error) {

	var candidates []AttackCandidate
	pieceSquares := pieceBitBoard.GetOccupiedSquares()
	for _, square := range pieceSquares {
		candidate, err := a.generateAttackCandidatesFromPieceAndSquare(piece, square, color, occupied)
		if err != nil {
			return []AttackCandidate{}, fmt.Errorf("generateAttacksFromPiece: %w", err)
		}
		candidates = append(candidates, candidate)
	}
	return candidates, nil
}

func (a *AttacksGenerator) generateAttacksFromSide(
	side board.Side,
	color board.SideColor,
	occupied board.BitBoard) ([]AttackCandidate, error) {

	var candidates []AttackCandidate
	for piece, pieceBitBoard := range side.Pieces {
		pieceCandidates, err := a.generateAttacksFromPiece(board.PieceType(piece), pieceBitBoard, color, occupied)
		if err != nil {
			return []AttackCandidate{}, fmt.Errorf("generateAttacksFromSide: %w", err)
		}
		candidates = append(candidates, pieceCandidates...)
	}
	return candidates, nil
}

func (a *AttacksGenerator) GenerateAttacksFromPosition(position *positionmodel.Position) ([]AttackCandidate, error) {
	occupied := position.Board.GetOccupied()
	color := position.ActiveColor
	var side board.Side
	if color == board.White {
		side = position.Board.White
	} else {
		side = position.Board.Black
	}

	candidates, err := a.generateAttacksFromSide(side, color, occupied)
	if err != nil {
		return []AttackCandidate{}, fmt.Errorf("GenerateAttacksFromPosition: %w", err)
	}
	return candidates, nil
}

func (a *AttacksGenerator) modifyEnemyAttacksFromPieceAndSquare(
	enemy *board.BitBoard,
	square board.Square,
	piece board.PieceType,
	color board.SideColor,
	occupied board.BitBoard) error {
	attacks, err := a.getAttacksFromPieceAndSquare(square, piece, color, occupied)
	if err != nil {
		return fmt.Errorf("modifyEnemyAttacksFromPieceAndSquare: %w", err)
	}
	*enemy |= attacks
	return nil
}

func (a *AttacksGenerator) modifyEnemyAttacksMaskFromPiece(
	enemy *board.BitBoard,
	pieceBitBoard, occupied board.BitBoard,
	piece board.PieceType,
	color board.SideColor) error {
	pieceSquares := pieceBitBoard.GetOccupiedSquares()
	for _, square := range pieceSquares {
		if err := a.modifyEnemyAttacksFromPieceAndSquare(enemy, square, piece, color, occupied); err != nil {
			return fmt.Errorf("modifyEnemyAttacksMaskFromPiece: %w", err)
		}
	}
	return nil
}

func (a *AttacksGenerator) modifyEnemyAttacksMaskFromSide(
	enemy *board.BitBoard,
	side board.Side,
	occupied board.BitBoard,
	color board.SideColor) error {

	for pieceType, pieceBitBoard := range side.Pieces {
		piece := board.PieceType(pieceType)
		if err := a.modifyEnemyAttacksMaskFromPiece(enemy, pieceBitBoard, occupied, piece, color); err != nil {
			return fmt.Errorf("ModifyEnemyAttacksMaskFromSide: %w", err)
		}
	}

	return nil
}

func (a *AttacksGenerator) GenerateEnemyAttacksMaskFromPosition(position *positionmodel.Position) (board.BitBoard, error) {
	occupied := position.Board.GetOccupied()
	var color board.SideColor
	if position.ActiveColor == board.White {
		color = board.Black
	} else {
		color = board.White
	}

	var side board.Side
	if color == board.White {
		side = position.Board.White
	} else {
		side = position.Board.Black
	}
	var enemyAttacks board.BitBoard
	if err := a.modifyEnemyAttacksMaskFromSide(&enemyAttacks, side, occupied, color); err != nil {
		return 0, fmt.Errorf("GenerateEnemyAttacksMaskFromPosition: %w", err)
	}
	return enemyAttacks, nil
}
