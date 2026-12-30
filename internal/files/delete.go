package files

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
)

// isDirEmpty reports whether dir contains no entries.
func isDirEmpty(dir string) (bool, error) {
	f, err := os.Open(dir)
	if err != nil {
		return false, err
	}
	defer f.Close()

	_, err = f.Readdirnames(1)
	if errors.Is(err, io.EOF) {
		return true, nil
	}
	return false, err
}

// DeleteEmptyDirectories iteratively deletes all empty subdirectories within root.
// It will delete the root directory if it becomes empty.
func DeleteEmptyDirectories(root string) error {
	dirs := []string{root}

	// Collect all subdirectories top-down (BFS).
	for i := 0; i < len(dirs); i++ {
		entries, err := os.ReadDir(dirs[i])
		if err != nil {
			return err
		}

		for _, entry := range entries {
			if entry.IsDir() {
				dirs = append(dirs, filepath.Join(dirs[i], entry.Name()))
			}
		}
	}

	// Delete empty directories bottom-up, include root if needed
	for _, dir := range slices.Backward(dirs) {
		empty, err := isDirEmpty(dir)
		if err != nil {
			return err
		}

		if empty {
			if err := os.Remove(dir); err != nil {
				return err
			}
		}
	}

	return nil
}
