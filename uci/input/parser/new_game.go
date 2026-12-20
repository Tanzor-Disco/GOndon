package parser

import ()

type NewGameCommand struct{}

func (c NewGameCommand) isCommand() {}

func parseNewGame(args []string) (Command, error) {
	return NewGameCommand{}, nil
}
