package parser

import ()

type DebugOnCommand struct{}

func (c DebugOnCommand) isCommand() {}

func parseDebug(args []string) (Command, error) {
	return DebugOnCommand{}, nil
}
