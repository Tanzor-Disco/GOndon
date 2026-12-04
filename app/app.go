package app

import (
	"github.com/tanzor-disco/gondon/chess/builder"
	"github.com/tanzor-disco/gondon/chess/engine/movegen"
	"github.com/tanzor-disco/gondon/uci"
	"github.com/tanzor-disco/gondon/uci/output"
	"github.com/tanzor-disco/gondon/uci/parser"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/position"

	"fmt"
)

type App struct {
	position      *positionmodel.Position
	moveGenerator movegen.MoveGenerator // may want to add this to engine struct and keep the engine
}

func NewApp() (App, error) {
	moveGenerator, err := movegen.NewMoveGenerator()
	if err != nil {
		return App{}, fmt.Errorf("NewApp: %w", err)
	}
	return App{
		moveGenerator: moveGenerator,
	}, nil
}

func (a *App) handleCommand(command parser.Command) (output.Output, error) {
	switch cmd := command.(type) {
	case parser.UCICommand:
		return output.UCIOutput{}, nil
	case parser.IsReadyCommand:
		return output.ReadyOutput{}, nil
	case parser.PositionCommand:
		var err error
		position, err := builder.BuildPosition(cmd.Position)
		if err != nil {
			return nil, fmt.Errorf("handleCommand: %w", err)
		}
		a.position = &position
		return output.EmptyOutput{}, nil // temporary; should think of a better way
	case parser.GoCommand:
		moves, err := a.moveGenerator.GenerateMovesFromPosition(a.position)
		if err != nil {
			return nil, fmt.Errorf("handleCommand: %w", err)
		}
		fmt.Println(moves)
	}

	return nil, fmt.Errorf("handleCommand: invalid command encountered: %v", command)
}

func (a *App) Run() error {
	UCIHandler := uci.NewUCIHandler()

	for {
		command, err := UCIHandler.GetCommand()
		if err != nil {
			return fmt.Errorf("Run: %w", err)
		}

		outputType, err := a.handleCommand(command)
		if err != nil {
			return fmt.Errorf("Run: %w", err)
		}

		if err := UCIHandler.UCIWriter.WriteOutput(outputType); err != nil {
			return fmt.Errorf("Run: %w", err)
		}
	}
}
