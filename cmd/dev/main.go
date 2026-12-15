package main

import (
	"fmt"
	"github.com/tanzor-disco/gondon/chess/builder"
	"github.com/tanzor-disco/gondon/chess/engine/movegen"
	"github.com/tanzor-disco/gondon/chess/engine/search/movescoring"
	"github.com/tanzor-disco/gondon/uci/input"
	"github.com/tanzor-disco/gondon/uci/input/parser"
	"reflect"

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
	generator, err := movegen.NewMoveGenerator()
	if err != nil {
		log.Fatal(err)
	}

	original := position

	moves, err := generator.GenerateMovesFromPosition(&position)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Original moves: %d\n", len(moves))

	// TEST 1: Проверка сортировки
	beforeSorting := position

	sortedMoves := movescoring.GetMovesSortedByScore(&position, moves)

	if !reflect.DeepEqual(beforeSorting, position) {
		fmt.Println("FAIL: sorting modified position")
	} else {
		fmt.Println("PASS: sorting did not modify position")
	}

	// TEST 2: Проверка применения ходов
	for i, move := range sortedMoves {
		beforeMove := position

		_, err := position.MakeMoveWithCopy(move)
		if err != nil {
			panic(err)
		}

		if !reflect.DeepEqual(beforeMove, position) {
			fmt.Printf("FAIL: move %d modified original position: %+v\n", i, move)
		}
	}

	fmt.Println("Finished testing MakeMoveWithCopy")

	// TEST 3: Проверка исходной позиции
	if !reflect.DeepEqual(original, position) {
		fmt.Println("FAIL: original position changed")
	} else {
		fmt.Println("PASS: original position unchanged")
	}
}
