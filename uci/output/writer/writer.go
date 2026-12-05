package writer

import (
	"bufio"
	"fmt"
	"os"

	"github.com/tanzor-disco/gondon/uci/output/commands"
)

type UCIWriter struct {
	writer *bufio.Writer
}

func NewUCIWriter() UCIWriter {
	return UCIWriter{
		writer: bufio.NewWriter(os.Stdout),
	}
}

func (w *UCIWriter) WriteOutput(output commands.Output) error {
	defer w.writer.Flush()
	if _, err := w.writer.WriteString(output.GetOutput()); err != nil {
		return fmt.Errorf("WriteOutput: %w", err)
	}
	return nil
}
