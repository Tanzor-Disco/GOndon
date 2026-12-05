package input

import (
	"github.com/tanzor-disco/gondon/uci/input/parser"

	"bufio"
	"fmt"
	"os"
)

type InputHandler struct {
	scanner *bufio.Scanner
}

func NewInputHandler() InputHandler {
	return InputHandler{
		scanner: bufio.NewScanner(os.Stdin),
	}
}

func (h *InputHandler) scanCommand() (string, error) {
	if !h.scanner.Scan() {
		return "", fmt.Errorf("scanCommand: %w", h.scanner.Err())
	}
	return h.scanner.Text(), nil
}

func (h *InputHandler) GetCommand() (parser.Command, error) {
	input, err := h.scanCommand()
	if err != nil {
		return nil, fmt.Errorf("GetCommand: %w", err)
	}
	command, err := parser.ParseCommand(input)
	if err != nil {
		return nil, fmt.Errorf("GetCommand: %w", err)
	}
	return command, nil
}
