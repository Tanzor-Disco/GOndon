package apphandlers

import (
	"fmt"

	"github.com/tanzor-disco/gondon/chess/engine"
	"github.com/tanzor-disco/gondon/uci/input/parser"
	"github.com/tanzor-disco/gondon/uci/output/commands"
	"github.com/tanzor-disco/gondon/uci/output/writer"
	positionmodel "github.com/tanzor-disco/gondon/utils/models/builderposition"
)

const (
	defaultDepth = 5
)

func HandleGoCommand(
	command parser.GoCommand,
	writer *writer.UCIWriter,
	position *positionmodel.Position,
	engine *engine.Engine) error {

	if position == nil {
		return fmt.Errorf("HandleGoCommand: given nil position as an argument")
	}

	depth := defaultDepth
	if command.Depth != nil {
		depth = *command.Depth
	}

	searchResult, err := engine.FindBestMovesFromPosition(position, depth)
	if err != nil {
		return fmt.Errorf("HandleGoCommand: %w", err)
	}

	output := commands.NewGoOutput(searchResult, depth)
	writer.WriteOutput(output)
	return nil
}
