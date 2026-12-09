package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveGeneratedAssetsPreservesHandwrittenFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"old.png", "old.go", "partial.png", "geometry.go", "geometry_test.go"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := removeGeneratedAssets(dir); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"old.png", "old.go", "partial.png"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("generated file %s still exists or could not be checked: %v", name, err)
		}
	}
	for _, name := range []string{"geometry.go", "geometry_test.go"} {
		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(content) != name {
			t.Errorf("handwritten file %s changed: %q, %v", name, content, err)
		}
	}
}
