package cli

import (
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteOutputReportsWriterFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output.txt")
	sentinel := errors.New("fixture encoder failure")
	err := writeOutput(path, func(io.Writer) error { return sentinel })
	if !errors.Is(err, sentinel) || !strings.Contains(err.Error(), path) {
		t.Fatalf("expected wrapped writer failure and path: %v", err)
	}
}
