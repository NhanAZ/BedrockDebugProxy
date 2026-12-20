package appdata

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveMovesPreviousDirectory(t *testing.T) {
	root := t.TempDir()
	previous := filepath.Join(root, previousDirectoryName)
	if err := os.MkdirAll(filepath.Join(previous, "accounts"), 0o700); err != nil {
		t.Fatal(err)
	}
	want := []byte("synthetic cache metadata")
	if err := os.WriteFile(filepath.Join(previous, "accounts", "accounts.json"), want, 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := resolve(root)
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join(root, directoryName) {
		t.Fatalf("resolved path = %q", got)
	}
	contents, err := os.ReadFile(filepath.Join(got, "accounts", "accounts.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != string(want) {
		t.Fatalf("migrated contents = %q", contents)
	}
	if _, err := os.Lstat(previous); !os.IsNotExist(err) {
		t.Fatalf("previous directory still exists, error = %v", err)
	}
}

func TestResolveKeepsExistingDestinationAndPreviousDirectory(t *testing.T) {
	root := t.TempDir()
	previous := filepath.Join(root, previousDirectoryName)
	current := filepath.Join(root, directoryName)
	if err := os.MkdirAll(previous, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(current, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(previous, "legacy.txt"), []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(current, "current.txt"), []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := resolve(root)
	if err != nil {
		t.Fatal(err)
	}
	if got != current {
		t.Fatalf("resolved path = %q", got)
	}
	if _, err := os.Stat(filepath.Join(previous, "legacy.txt")); err != nil {
		t.Fatalf("previous data changed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(current, "current.txt")); err != nil {
		t.Fatalf("current data changed: %v", err)
	}
}

func TestResolveDoesNotCreateMissingDirectory(t *testing.T) {
	root := t.TempDir()
	got, err := resolve(root)
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join(root, directoryName) {
		t.Fatalf("resolved path = %q", got)
	}
	if _, err := os.Lstat(got); !os.IsNotExist(err) {
		t.Fatalf("resolve created the directory, error = %v", err)
	}
}
