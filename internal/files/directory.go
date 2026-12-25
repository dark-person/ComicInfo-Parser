package files

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// SafeRenameFolder renames oldPath to newPath. If newPath already exists,
// it appends a numeric suffix (-1, -2, ...) until an available name is found.
// It returns the final path used.
func SafeRenameFolder(oldPath, newPath string) (string, error) {
	oldPath = filepath.Clean(oldPath)
	newPath = filepath.Clean(newPath)

	// No-op if the source and destination are identical
	if oldPath == newPath {
		return oldPath, nil
	}

	targetPath := newPath // Use as loop indicator
	for i := 1; ; i++ {
		_, err := os.Stat(targetPath)

		if errors.Is(err, os.ErrNotExist) {
			// Path is available; proceed with rename
			if err := os.Rename(oldPath, targetPath); err != nil {
				return "", err
			}
			return targetPath, nil
		}

		if err != nil {
			// Return unexpected errors (e.g., permission denied)
			return "", err
		}

		// Path exists; try the next numbered suffix
		// The loop will continue if this target path is failed
		targetPath = fmt.Sprintf("%s-%d", newPath, i)
	}
}
