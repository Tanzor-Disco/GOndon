package main

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/board"
)

func main() {
	square, _ := board.GetSquareFromRankAndFile(7, 5)
	fmt.Println(board.IsValidSquare(square))
}
