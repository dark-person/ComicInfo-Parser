package services

import (
	"io/fs"
	"path/filepath"

	"github.com/dark-person/comicinfo-parser/internal/dircheck"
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
