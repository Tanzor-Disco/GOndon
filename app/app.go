package app

import (
	"github.com/tanzor-disco/gondon/app/apphandlers"
	"github.com/tanzor-disco/gondon/chess/engine"
	"github.com/tanzor-disco/gondon/uci/input"
	"github.com/tanzor-disco/gondon/uci/input/parser"
	"github.com/tanzor-disco/gondon/uci/output/commands"
	"github.com/tanzor-disco/gondon/uci/output/writer"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"

	"fmt"
)

type App struct {
	position *positionmodel.Position
	engine   engine.Engine // may want to add this to engine struct and keep the engine
	writer   writer.UCIWriter
}

func NewApp() (App, error) {
	engine, err := engine.NewEngine()
	if err != nil {
		return App{}, fmt.Errorf("NewApp: %w", err)
	}
	return App{
		engine: engine,
		writer: writer.NewUCIWriter(),
	}, nil
}

func (a *App) handleCommand(command parser.Command) error {
	switch command := command.(type) {
	case parser.UCICommand:
		if err := a.writer.WriteOutput(commands.UCIOutput{}); err != nil {
			return fmt.Errorf("handleCommand: %w", err)
		}

	case parser.IsReadyCommand:
		if err := a.writer.WriteOutput(commands.ReadyOutput{}); err != nil {
			return fmt.Errorf("handleCommand: %w", err)
		}

	case parser.PositionCommand:
		position, err := apphandlers.HandlePositionCommand(command)
		if err != nil {
			return fmt.Errorf("handleCommand: %w", err)
		}
		a.position = &position

	case parser.GoCommand:
		if err := apphandlers.HandleGoCommand(command, &a.writer, a.position, &a.engine); err != nil {
			return fmt.Errorf("handleCommand: %w", err)
		}

	case parser.DebugOnCommand:
		return nil // TODO: add debug behavior

	case parser.NewGameCommand:
		a.position = nil

	default:
		return fmt.Errorf("handleCommand: invalid command encountered: %v", command)
	}
	return nil
}

func (a *App) Run() error {

	inputHandler := input.NewInputHandler()

	for {
		command, err := inputHandler.GetCommand()
		if err != nil {
			return fmt.Errorf("Run: %w", err)
		}

		if err := a.handleCommand(command); err != nil {
			return fmt.Errorf("Run: %w", err)
		}
	}
}
