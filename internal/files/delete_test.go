package files

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeleteEmptyDirectories(t *testing.T) {
	// Test for empty root is deleted
	t.Run("empty root", func(t *testing.T) {
		root := t.TempDir()

		err := DeleteEmptyDirectories(root)
		assert.NoError(t, err)
		assert.NoDirExists(t, root)
	})

	// Nested empty directories are all deleted including root
	t.Run("nested empty", func(t *testing.T) {
		root := t.TempDir()

		// Setup
		require.NoError(t, os.MkdirAll(filepath.Join(root, "a", "b", "c"), 0o755))
		require.NoError(t, os.MkdirAll(filepath.Join(root, "d", "e"), 0o755))

		err := DeleteEmptyDirectories(root)
		assert.NoError(t, err)

		// Verify folder structure
		assert.NoDirExists(t, root)
		assert.NoDirExists(t, filepath.Join(root, "a"))
		assert.NoDirExists(t, filepath.Join(root, "d"))
	})

	// Mixed empty folder & non-empty folder
	t.Run("mixed", func(t *testing.T) {
		root := t.TempDir()

		// Setup
		require.NoError(t, os.MkdirAll(filepath.Join(root, "empty1", "nested"), 0o755))
		require.NoError(t, os.MkdirAll(filepath.Join(root, "keep", "empty2"), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(root, "keep", "file.txt"), []byte("data"), 0o644))

		err := DeleteEmptyDirectories(root)
		assert.NoError(t, err)

		// Verify folder structure
		assert.DirExists(t, root)
		assert.DirExists(t, filepath.Join(root, "keep"))
		assert.FileExists(t, filepath.Join(root, "keep", "file.txt"))

		assert.NoDirExists(t, filepath.Join(root, "empty1"))
		assert.NoDirExists(t, filepath.Join(root, "keep", "empty2"))
	})

	// root containing only files is preserved
	t.Run("only file", func(t *testing.T) {
		root := t.TempDir()

		// Setup
		require.NoError(t, os.WriteFile(filepath.Join(root, "rootfile.txt"), []byte("data"), 0o644))

		err := DeleteEmptyDirectories(root)
		assert.NoError(t, err)

		// Verify folder structure
		assert.DirExists(t, root)
		assert.FileExists(t, filepath.Join(root, "rootfile.txt"))
	})

	// Not exist root folder, error
	t.Run("non-exist", func(t *testing.T) {
		root := t.TempDir()

		// Setup
		require.NoError(t, os.RemoveAll(root))

		err := DeleteEmptyDirectories(root)
		assert.Error(t, err)
		assert.ErrorIs(t, err, os.ErrNotExist)
	})

	// Root is actual file
	t.Run("not directory", func(t *testing.T) {
		filePath := filepath.Join(t.TempDir(), "not_a_dir.txt")
		require.NoError(t, os.WriteFile(filePath, []byte("data"), 0o644))

		err := DeleteEmptyDirectories(filePath)
		assert.Error(t, err)
	})
}
