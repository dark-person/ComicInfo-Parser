package files

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSafeRenameFolder(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		tmpDir := t.TempDir()
		oldPath := filepath.Join(tmpDir, "source")
		newPath := filepath.Join(tmpDir, "target")

		require.NoError(t, os.Mkdir(oldPath, 0755))
		// Add a file inside to verify contents are preserved
		require.NoError(t, os.WriteFile(filepath.Join(oldPath, "test.txt"), []byte("hello"), 0644))

		finalPath, err := SafeRenameFolder(oldPath, newPath)
		require.NoError(t, err)
		assert.Equal(t, newPath, finalPath)

		assert.NoDirExists(t, oldPath)
		assert.DirExists(t, newPath)
		assert.FileExists(t, filepath.Join(newPath, "test.txt"))
	})

	t.Run("number-suffix-1", func(t *testing.T) {
		tmpDir := t.TempDir()
		oldPath := filepath.Join(tmpDir, "source")
		newPath := filepath.Join(tmpDir, "target")

		require.NoError(t, os.Mkdir(oldPath, 0755))
		require.NoError(t, os.Mkdir(newPath, 0755))

		finalPath, err := SafeRenameFolder(oldPath, newPath)
		require.NoError(t, err)

		expectedPath := newPath + "-1"
		assert.Equal(t, expectedPath, finalPath)
		assert.NoDirExists(t, oldPath)
		assert.DirExists(t, newPath)
		assert.DirExists(t, expectedPath)
	})

	t.Run("number-suffix-2", func(t *testing.T) {
		tmpDir := t.TempDir()
		oldPath := filepath.Join(tmpDir, "source")
		newPath := filepath.Join(tmpDir, "target")

		require.NoError(t, os.Mkdir(oldPath, 0755))
		require.NoError(t, os.Mkdir(newPath, 0755))
		require.NoError(t, os.Mkdir(newPath+"-1", 0755))

		finalPath, err := SafeRenameFolder(oldPath, newPath)
		require.NoError(t, err)

		expectedPath := newPath + "-2"
		assert.Equal(t, expectedPath, finalPath)
		assert.NoDirExists(t, oldPath)
		assert.DirExists(t, expectedPath)
	})

	t.Run("identical", func(t *testing.T) {
		tmpDir := t.TempDir()
		dirPath := filepath.Join(tmpDir, "same")
		require.NoError(t, os.Mkdir(dirPath, 0755))

		// Include trailing slash to verify filepath.Clean normalization
		finalPath, err := SafeRenameFolder(dirPath, dirPath+string(os.PathSeparator))
		require.NoError(t, err)
		assert.Equal(t, dirPath, finalPath)
		assert.DirExists(t, dirPath)
	})

	t.Run("source not exist", func(t *testing.T) {
		tmpDir := t.TempDir()
		oldPath := filepath.Join(tmpDir, "non-existent")
		newPath := filepath.Join(tmpDir, "target")

		finalPath, err := SafeRenameFolder(oldPath, newPath)
		assert.ErrorIs(t, err, os.ErrNotExist)
		assert.Empty(t, finalPath)
	})
}
