package flatten

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/dark-person/comicinfo-parser/internal/dircheck"
	"github.com/dark-person/comicinfo-parser/internal/files"
)

// findValidComicFoldersOrCbz will find all valid comic folder & .cbz files in target path.
func findValidComicFoldersOrCbz(target string) (comicFolders []string, cbzFiles []string, e error) {
	comicFolders = make([]string, 0)
	cbzFiles = make([]string, 0)

	err := filepath.Walk(target, func(path string, info fs.FileInfo, err error) error {
		// Record cbz file
		if !info.IsDir() && strings.EqualFold(filepath.Ext(path), ".cbz") {
			cbzFiles = append(cbzFiles, path)
			return nil
		}

		// Ignore non-directory
		if !info.IsDir() {
			return nil
		}

		// Check if directory fulfill as comic folder
		isValid, err2 := dircheck.CheckIfComicFolder(path)
		if err2 != nil {
			return err2
		}

		// Record directory if valid
		if isValid {
			comicFolders = append(comicFolders, path)
		}

		return nil
	})

	if err != nil {
		return []string{}, []string{}, err
	}

	return comicFolders, cbzFiles, nil
}

// FlattenFolderStructure recursively finds all valid comic folders and .cbz files
// in target directory, and moves them directly into target directory.
//
// Comic folder name conflicts are resolved with numeric suffixes (-1, -2, ...).
// Leftover empty directories, non-comic folders, and non-.cbz files are left in place.
func FlattenFolderStructure(target string) error {
	// Ensure target is an existing directory
	if !files.IsDirectoryExist(target) {
		return fmt.Errorf("not a valid folder: %s", target)
	}

	// Find all comic folder & cbz file first
	comicFolders, cbz, err := findValidComicFoldersOrCbz(target)
	if err != nil {
		return err
	}

	// Move cbz file to target folder (parent)
	for _, item := range cbz {
		base := filepath.Base(item)
		dest := filepath.Join(target, base)

		err = files.MoveFile(item, dest)
		if err != nil {
			return err
		}
	}

	// Move comic folder to target folder (parent)
	for _, folder := range comicFolders {
		base := filepath.Base(folder)
		dest := filepath.Join(target, base)

		_, err = files.SafeRenameFolder(folder, dest)
		if err != nil {
			return err
		}
	}

	// No error occur
	return nil
}
