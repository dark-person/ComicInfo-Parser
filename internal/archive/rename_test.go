package archive

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func createDummyZip(zipPath string) {
	os.MkdirAll(filepath.Dir(zipPath), 0755)

	// Create a zip file
	file1, _ := os.Create(zipPath)
	file1.Close()
}

func TestRenameZip(t *testing.T) {
	// Create a temp directory
	tempDir := t.TempDir()

	type testCase struct {
		zipPath      string
		opt          RenameOption
		expectedPath string
	}

	tests := []testCase{
		{"case1.zip", NoWrap(), "case1.cbz"},
		{"case2.zip", UseDefaultWrap(), "case2/case2.cbz"},
		{"case3.zip", UseCustomWrap("def"), "def/case3.cbz"},

		// Check custom wrap with space
		{"case4.zip", UseCustomWrap("ghi "), "ghi/case4.cbz"},
		{"case5.zip", UseCustomWrap(" jkl"), "jkl/case5.cbz"},
	}

	for _, tt := range tests {
		path := filepath.Join(tempDir, tt.zipPath)

		// create dummy zip
		createDummyZip(path)

		// Run function
		err := RenameZip(path, tt.opt)
		assert.NoError(t, err)

		// Check cbz file exists
		dest, openErr := os.Open(filepath.Join(tempDir, tt.expectedPath))
		assert.NoError(t, openErr)
		defer dest.Close()
	}
}

// TestRenameCbz verifies renaming .cbz files to .zip and error handling for invalid inputs.
func TestRenameCbz(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		tests := []struct {
			name         string
			relPath      string
			expectedPath string
		}{
			{
				name:         "lowercase ext in subfolder",
				relPath:      filepath.Join("tmp", "hello.cbz"),
				expectedPath: filepath.Join("tmp", "hello.zip"),
			},
			{
				name:         "uppercase ext",
				relPath:      "UPPER.CBZ",
				expectedPath: "UPPER.zip",
			},
			{
				name:         "multiple dots",
				relPath:      "comic.vol.1.cbz",
				expectedPath: "comic.vol.1.zip",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				tempDir := t.TempDir()
				srcPath := filepath.Join(tempDir, tt.relPath)
				expectedPath := filepath.Join(tempDir, tt.expectedPath)

				require.NoError(t, os.MkdirAll(filepath.Dir(srcPath), 0755))
				require.NoError(t, os.WriteFile(srcPath, []byte("dummy"), 0644))

				err := RenameCbz(srcPath)
				assert.NoError(t, err)

				// Verify rename success
				assert.FileExists(t, expectedPath)
				assert.NoFileExists(t, srcPath)
			})
		}
	})

	t.Run("unsupported", func(t *testing.T) {
		tests := []struct {
			name     string
			filename string
		}{
			{name: "zip file", filename: "archive.zip"},
			{name: "txt file", filename: "notes.txt"},
			{name: "no extension", filename: "no-ext"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				tempDir := t.TempDir()
				srcPath := filepath.Join(tempDir, tt.filename)
				require.NoError(t, os.WriteFile(srcPath, []byte("dummy"), 0644))

				err := RenameCbz(srcPath)
				assert.Error(t, err)
				assert.ErrorContains(t, err, "unsupported file extension")
			})
		}
	})

	t.Run("non-existent cbz file", func(t *testing.T) {
		srcPath := filepath.Join(t.TempDir(), "missing.cbz")

		err := RenameCbz(srcPath)
		assert.Error(t, err)
		assert.ErrorIs(t, err, os.ErrNotExist)
	})

	t.Run("directory with cbz suffix", func(t *testing.T) {
		dirPath := filepath.Join(t.TempDir(), "folder.cbz")
		require.NoError(t, os.MkdirAll(dirPath, 0755))

		err := RenameCbz(dirPath)
		assert.Error(t, err)
		assert.ErrorContains(t, err, "is a directory")
	})

	t.Run("dest zip already exists", func(t *testing.T) {
		tempDir := t.TempDir()
		srcPath := filepath.Join(tempDir, "book.cbz")
		destPath := filepath.Join(tempDir, "book.zip")

		require.NoError(t, os.WriteFile(srcPath, []byte("cbz-data"), 0644))
		require.NoError(t, os.WriteFile(destPath, []byte("existing-zip"), 0644))

		err := RenameCbz(srcPath)
		assert.Error(t, err)
		assert.ErrorContains(t, err, "already exists")
	})
}
