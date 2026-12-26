package search

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/board"
	"github.com/tanzor-disco/gondon/chess/engine/eval"
	"github.com/tanzor-disco/gondon/chess/engine/search/movescoring"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/position"
)

const (
	checkmatedEvaluation = -30000
	stalemateEvaluation  = 0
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
	kingInCheck := position.Board.Sides[position.ActiveColor].Pieces[board.King]&enemyAttacks != 0
	return kingInCheck, nil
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

	return stalemateEvaluation, true, nil
}

func (h *searchHandler) processPositionMoves(
	position *positionmodel.Position,
	depth int,
	alpha, beta float32,
	moves []board.Move,
	usePruning, useMoveSort bool) (SearchResult, error) {

	candidates, err := h.generator.GenerateMovesFromPosition(position)
	if err != nil {
		return SearchResult{}, fmt.Errorf("processPositionMoves: %w", err)
	}
	if useMoveSort {
		candidates = movescoring.GetMovesSortedByScore(position, candidates)
	}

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

		result, err := h.getPositionEvaluation(&newPosition, depth-1, -beta, -alpha, append(moves, move), usePruning, useMoveSort)
		if err != nil {
			return SearchResult{}, fmt.Errorf("processPositionMoves: %w", err)
		}
		result.Eval = -result.Eval
		if usePruning && result.Eval >= beta {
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
	moves []board.Move,
	usePruning, useMoveSort bool) (SearchResult, error) {

	// if alpha > beta {
	//    panic(fmt.Sprintf(
	//        "invalid window: depth=%d alpha=%d beta=%d",
	//        depth, alpha, beta,
	//    ))
	// }

	if depth == 0 {

		resultEval, err := eval.EvaluatePosition(h.generator, position)
		if err != nil {
			return SearchResult{}, fmt.Errorf("getPositionEvaluation: %w", err)
		}
		if position.ActiveColor == board.Black {
			resultEval = -resultEval
		}

		result := newSearchResult(resultEval, moves)
		return result, nil
	}

	best, err := h.processPositionMoves(position, depth, alpha, beta, moves, usePruning, useMoveSort)
	if err != nil {
		return SearchResult{}, fmt.Errorf("getPositionEvaluation: %w", err)
	}
	return best, nil
}
