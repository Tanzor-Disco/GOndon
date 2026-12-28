package search

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine/search/movescoring"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"
)

const (
	checkmatedEvaluation = -30000
	drawEvaluation       = 0
)

type SearchResult struct {
	Eval  float32
	Moves []board.Move
}

func newSearchResult(eval float32, moves []board.Move) SearchResult {
	result := SearchResult{
		Moves: make([]board.Move, len(moves)),
	}
	copy(result.Moves, moves)
	result.Eval = eval
	return result
}

func (h *searchHandler) gotCheckmated(position *positionmodel.Position) (bool, error) {
	enemyAttacks, err := h.generator.GenerateEnemyAttacksMaskFromPosition(position)
	if err != nil {
		return false, fmt.Errorf("gotCheckmated: %w", err)
	}
	kingGotCheckmated := position.Board.Sides[position.ActiveColor].Pieces[board.King]&enemyAttacks != 0
	return kingGotCheckmated, nil
}

func (h *searchHandler) checkCheckmateAndStalemate(
	position *positionmodel.Position,
	candidates []board.Move) (float32, bool, error) {

	if len(candidates) != 0 {
		return 0, false, nil
	}

	ok, err := h.gotCheckmated(position)
	if err != nil {
		return 0, false, fmt.Errorf("checkCheckmateAndStalemate: %w", err)
	}
	if ok {
		return checkmatedEvaluation, true, nil
	}

	return drawEvaluation, true, nil
}

func (h *searchHandler) gotThreeMoveDraw(position *positionmodel.Position) bool {
	amount := h.gamePositions.GetPositionOccurenceAmount(position)
	if amount+1 == 3 {
		return true
	}
	return false
}

func (h *searchHandler) processPositionMoves(
	position *positionmodel.Position,
	depth int,
	alpha, beta float32,
	moves []board.Move) (SearchResult, error) {

	candidates, err := h.generator.GenerateMovesFromPosition(position)
	if err != nil {
		return SearchResult{}, fmt.Errorf("processPositionMoves: %w", err)
	}
	candidates = movescoring.GetMovesSortedByScore(position, candidates)

	eval, ok, err := h.checkCheckmateAndStalemate(position, candidates)
	if err != nil {
		return SearchResult{}, fmt.Errorf("processPositionMoves: %w", err)
	}
	if ok {
		return newSearchResult(eval, moves), nil
	}

	var bestResult SearchResult
	bestResult.Eval = minPositionEval

	for _, move := range candidates {
		newPosition, err := position.MakeMoveWithCopy(move)
		if err != nil {
			return SearchResult{}, fmt.Errorf("processPositionMoves: %w", err)
		}

		result, err := h.getPositionEvaluation(&newPosition, depth-1, -beta, -alpha, append(moves, move))
		if err != nil {
			return SearchResult{}, fmt.Errorf("processPositionMoves: %w", err)
		}
		result.Eval = -result.Eval
		if result.Eval >= beta {
			return result, nil
		}

		alpha = max(result.Eval, alpha)

		if bestResult.Eval < result.Eval {
			bestResult = result
		}
	}
	return bestResult, nil
}

func (h *searchHandler) getPositionEvaluation(
	position *positionmodel.Position,
	depth int,
	alpha, beta float32,
	moves []board.Move) (SearchResult, error) {

	if depth == 0 {
		resultEval, err := h.quiescence(position, alpha, beta)
		if err != nil {
			return SearchResult{}, fmt.Errorf("getPositionEvaluation: %w", err)
		}

		result := newSearchResult(resultEval, moves)
		return result, nil
	}

	if h.gotThreeMoveDraw(position) {
		return newSearchResult(drawEvaluation, moves), nil
	}

	best, err := h.processPositionMoves(position, depth, alpha, beta, moves)
	if err != nil {
		return SearchResult{}, fmt.Errorf("getPositionEvaluation: %w", err)
	}
	return best, nil
}
