package main

import (
	"fmt"
	"github.com/tanzor-disco/gondon/chess/builder"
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

	fmt.Printf("%+v", position)

}
