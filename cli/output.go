package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// writeOutput propagates creation, write and close failures with the
// destination path. A failed generation can leave a partial set of outputs;
// callers must not treat it as successful or publish it.
func writeOutput(path string, write func(io.Writer) error) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create generated output %s: %w", path, err)
	}
	writeErr := write(f)
	closeErr := f.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return fmt.Errorf("write generated output %s: %w", path, err)
	}
	return nil
}

// strings.Builder is an infallible in-memory writer; the actual filesystem
// output is checked here rather than discarding fmt's file-write errors.
func writeOutputText(path, content string) error {
	return writeOutput(path, func(w io.Writer) error {
		_, err := io.WriteString(w, content)
		return err
	})
}
