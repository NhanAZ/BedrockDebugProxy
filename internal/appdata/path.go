package appdata

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	directoryName         = "BedrockEngineeringSuite"
	previousDirectoryName = "BedrockDebugProxy"
)

// Path returns the per-user application data directory. It moves the previous
// project directory into the new location when the new location does not exist.
func Path() (string, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate user configuration directory: %w", err)
	}
	return resolve(root)
}

func resolve(root string) (string, error) {
	if root == "" {
		return "", errors.New("user configuration directory is empty")
	}
	current := filepath.Join(root, directoryName)
	previous := filepath.Join(root, previousDirectoryName)

	if info, err := os.Lstat(current); err == nil {
		if !info.IsDir() {
			return "", fmt.Errorf("application data path %q is not a directory", current)
		}
		return current, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("inspect application data directory: %w", err)
	}

	info, err := os.Lstat(previous)
	if errors.Is(err, os.ErrNotExist) {
		return current, nil
	}
	if err != nil {
		return "", fmt.Errorf("inspect previous application data directory: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("previous application data path %q is not a directory", previous)
	}
	if err := os.Rename(previous, current); err != nil {
		if currentInfo, currentErr := os.Lstat(current); currentErr == nil && currentInfo.IsDir() {
			return current, nil
		}
		return "", fmt.Errorf("move previous application data directory: %w", err)
	}
	return current, nil
}
