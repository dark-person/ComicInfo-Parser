package services

import (
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/dark-person/comicinfo-parser/internal/archive"
	"github.com/dark-person/comicinfo-parser/internal/dircheck"
	"github.com/dark-person/comicinfo-parser/internal/files"
	"github.com/dark-person/comicinfo-parser/internal/plugins/flatten"
	"github.com/dark-person/comicinfo-parser/internal/plugins/formatter"
	"github.com/rs/zerolog/log"
)

// AutomationResp will pass automation result.
type AutomationResp struct {
	ErrorMessage string `json:"errorMessage"` // Error message if any, otherwise is empty
}

// findValidComicFolders will find all valid comic folder in target path
func findValidComicFolders(target string) ([]string, error) {
	comicFolders := make([]string, 0)

	err := filepath.Walk(target, func(path string, info fs.FileInfo, err error) error {
		// Ignore non directory
		if !info.IsDir() {
			return nil
		}

		log.Trace().Str("path", path).Msg("Walking")

		// Check if directory fulfill as comic folder
		isValid, err2 := dircheck.CheckIfComicFolder(path)
		if err2 != nil {
			return err2
		}

		// If it is invalid, then ignore
		if !isValid {
			return nil
		}

		// Marked this directory as it is valid
		comicFolders = append(comicFolders, path)
		return nil
	})

	if err != nil {
		return []string{}, err
	}

	return comicFolders, nil
}

// AutoGenerateXML will identify all comic folder by filepath.Walk,
// and generate ComicInfo.xml inside.
func (s *ComicService) AutoGenerateXML(target string) AutomationResp {
	// First locate all directory that is valid comic folder
	comicFolders, err := findValidComicFolders(target)

	log.Trace().Strs("folders", comicFolders).Err(err).Send()
	if err != nil {
		return AutomationResp{ErrorMessage: err.Error()}
	}

	// Loop directory
	for _, path := range comicFolders {
		// Start generate comicinfo
		resp := s.GetComicInfoWithRootFolder(target, path)
		if resp.ErrorMessage != "" {
			return AutomationResp{ErrorMessage: resp.ErrorMessage}
		}

		// Save comicinfo
		err := s.saveComicInfo(path, resp.ComicInfo)

		if err != nil {
			return AutomationResp{ErrorMessage: err.Error()}
		}
	}

	return AutomationResp{ErrorMessage: ""}
}

// FormatFoldersName will identify all comic folder by filepath.Walk,
// and rename their folder name to standard format.
func (s *ComicService) FormatFoldersName(target string) AutomationResp {
	// First locate all directory that is valid comic folder
	comicFolders, err := findValidComicFolders(target)

	log.Trace().Strs("folders", comicFolders).Err(err).Send()
	if err != nil {
		return AutomationResp{ErrorMessage: err.Error()}
	}

	// Prepare default rule set for formatter
	f := formatter.Default()

	// Rename folder
	for _, folder := range comicFolders {
		parent := filepath.Dir(folder)
		newBase := f.Format(filepath.Base(folder))
		newPath := filepath.Join(parent, newBase)

		// Skip if path unchanged, prevent IO
		if folder == newPath {
			continue
		}

		finalPath, err := files.SafeRenameFolder(folder, newPath)
		if err != nil {
			log.Warn().Err(err).Msg("Failed to rename, skipped")
			continue
		}

		log.Trace().
			Str("old path", folder).
			Str("new path", finalPath).
			Msg("folder formatted and renamed.")
	}

	return AutomationResp{ErrorMessage: ""}
}

// RenameCbzToZip will scan all .cbz files in the target directory by filepath.Walk,
// and rename them to .zip files.
func (s *ComicService) RenameCbzToZip(target string) AutomationResp {
	err := filepath.Walk(target, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Ignore directories and non-.cbz files
		if info.IsDir() || !strings.EqualFold(filepath.Ext(path), ".cbz") {
			return nil
		}

		if err := archive.RenameCbz(path); err != nil {
			log.Warn().Err(err).Str("path", path).Msg("Failed to rename .cbz to .zip, skipped")
			return nil
		}

		log.Trace().Str("path", path).Msg("cbz file renamed to zip.")
		return nil
	})

	if err != nil {
		return AutomationResp{ErrorMessage: err.Error()}
	}

	return AutomationResp{ErrorMessage: ""}
}

// FlattenFolderStructure will remove all nested folder structure in given target directory.
func (s *ComicService) FlattenFolderStructure(target string) AutomationResp {
	err := flatten.FlattenFolderStructure(target)

	if err != nil {
		return AutomationResp{ErrorMessage: err.Error()}
	}

	return AutomationResp{ErrorMessage: ""}
}

// DeleteEmptyDirectories will remove all empty folders in given target directory,
// including the target directory itself if it becomes empty.
func (s *ComicService) DeleteEmptyDirectories(target string) AutomationResp {
	err := files.DeleteEmptyDirectories(target)

	if err != nil {
		return AutomationResp{ErrorMessage: err.Error()}
	}

	return AutomationResp{ErrorMessage: ""}
}
