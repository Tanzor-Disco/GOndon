package main

import (
	"github.com/tanzor-disco/gondon/chess/builder"
	"github.com/tanzor-disco/gondon/chess/engine/eval"
	"github.com/tanzor-disco/gondon/chess/engine/movegen"
	"github.com/tanzor-disco/gondon/uci/input"
	"github.com/tanzor-disco/gondon/uci/input/parser"

	"fmt"
)

func main() {
	inputHandler := input.NewInputHandler()
	command, err := inputHandler.GetCommand()
	if err != nil {
		panic(err)
	}

	parserPosition, ok := command.(parser.PositionCommand)
	if !ok {
		panic("couldn't parse")

	}
	position, err := builder.BuildPosition(parserPosition.Position)
	if err != nil {
		panic(err)
	}

	generator, err := movegen.NewMoveGenerator()
	if err != nil {
		panic(err)
	}
	score, err := eval.EvaluatePosition(&generator, &position)
	if err != nil {
		panic(err)
	}
	fmt.Println(score)
}
