package main

import (
	"fmt"
	"log"

	"github.com/tanzor-disco/gondon/chess/engine/movegen/pseudo/pawn"
)

func main() {
	fmt.Println(pawn.GetPseudoLegalMovesFromPawn())
}
