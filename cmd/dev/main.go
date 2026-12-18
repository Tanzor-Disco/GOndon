package main

import (
	"fmt"
	"github.com/tanzor-disco/gondon/chess/builder"
	"github.com/tanzor-disco/gondon/testutils/testengine"
	"github.com/tanzor-disco/gondon/uci/input"
	"github.com/tanzor-disco/gondon/uci/input/parser"

	"log"
)

func main() {
	inputHandler := input.NewInputHandler()
	command, err := inputHandler.GetCommand()
	if err != nil {
		log.Fatal(err)
	}

	parserPosition, ok := command.(parser.PositionCommand)
	if !ok {
		log.Fatal("invalid command")

	}
	position, err := builder.BuildPosition(parserPosition.Position)
	if err != nil {
		log.Fatal(err)
	}

	engine, err := testengine.NewEngine()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("sort and pruning:", engine.FindBestMoveFromPosition(&position, 8, true, true))
	// fmt.Println("pruning only:",engine.FindBestMoveFromPosition(&position,5,true,false))
	// fmt.Println("sort only:",engine.FindBestMoveFromPosition(&position,5,false,true))
	// fmt.Println("nothing:",engine.FindBestMoveFromPosition(&position,5,false,false))
}
