package cli

import (
	"os"
	"path/filepath"
	"strings"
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

func TestGenerateReportsOutputCreateFailures(t *testing.T) {
	for _, name := range []string{"base.go", "amiga_like.go", "all.go", "all_test.go"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, name)
			if err := os.Mkdir(path, 0700); err != nil {
				t.Fatal(err)
			}
			err := generate(dir)
			if err == nil || !strings.Contains(err.Error(), path) {
				t.Fatalf("expected failing output path %q; got %v", path, err)
			}
			info, err := os.Stat(path)
			if err != nil || !info.IsDir() {
				t.Fatalf("collision directory was changed: %v", err)
			}
		})
	}
}

func TestRemoveGeneratedAssetsRefusesDirectoryBeforeRemovingFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"old.png", "old.go"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	collision := filepath.Join(dir, "z_collision.png")
	if err := os.Mkdir(collision, 0700); err != nil {
		t.Fatal(err)
	}
	if err := removeGeneratedAssets(dir); err == nil || !strings.Contains(err.Error(), collision) {
		t.Fatalf("expected directory collision error: %v", err)
	}
	for _, name := range []string{"old.png", "old.go"} {
		if content, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(content) != name {
			t.Fatalf("%s changed before collision was reported: %q %v", name, content, err)
		}
	}
}

func TestGalleryReportsOutputCreateFailures(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "readme.md.tmpl")
	if err := os.WriteFile(input, []byte("{{range .Frames}}{{.Name}}\n{{end}}"), 0600); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "readme.md")
	if err := os.Mkdir(output, 0700); err != nil {
		t.Fatal(err)
	}
	err := gallery(filepath.Join(dir, "images"), input, output)
	if err == nil || !strings.Contains(err.Error(), output) {
		t.Fatalf("expected README output path: %v", err)
	}
}
