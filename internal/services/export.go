package services

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dark-person/comicinfo-parser/internal/archive"
	"github.com/dark-person/comicinfo-parser/internal/comicinfo"
	"github.com/dark-person/comicinfo-parser/internal/dataprovider"
	"github.com/dark-person/comicinfo-parser/internal/dataprovider/cfgprov"
	"github.com/dark-person/comicinfo-parser/internal/dataprovider/fsprov"
	"github.com/dark-person/comicinfo-parser/internal/definitions"
	"github.com/dark-person/comicinfo-parser/internal/dircheck"
	"github.com/dark-person/comicinfo-parser/internal/plugins/dirprune"
	"github.com/dark-person/comicinfo-parser/internal/store"
	"github.com/rs/zerolog/log"
)

const comicInfoFile = "ComicInfo.xml"

// Perform Quick Export Action,
// where ComicInfo.xml file can not be modified before archived.
// The input directory MUST be absolute path.
//
// If error is occur, then return a string containing the error message.
// Otherwise, return empty string.
//
// This function will perform these task:
//  1. Scan the directory and create a ComicInfo.xml file
//  2. Archive the directory and xml file as .cbz file
//  3. Wrap the .cbz file with a folder to copy to komga
//
// This function is specific designed for komga folder structure.
func (s *ComicService) QuickExportKomga(inputDir string) string {
	if inputDir == "" {
		return "folder cannot be empty"
	}

	// Validate the directory
	isValid, err := dircheck.CheckIfComicFolder(inputDir)
	if err != nil {
		return err.Error()
	} else if !isValid {
		return "folder structure is not correct"
	}

	var prov dataprovider.DataProvider

	// Prepare empty comicinfo struct
	temp := comicinfo.New()
	c := &temp

	// Fil comicinfo by file system provider
	prov = fsprov.New(inputDir)
	c, err = prov.Fill(c)
	if err != nil {
		return err.Error()
	}

	// Fill by configuration
	prov = cfgprov.New(s.cfg, inputDir)
	c, err = prov.Fill(c)

	// Consider as acceptable error, log error only
	if err != nil {
		log.Debug().Err(err).Msg("acceptable error caught")
	}

	// Write ComicInfo.xml
	err = s.saveComicInfoWithHistory(inputDir, c)
	if err != nil {
		return err.Error()
	}

	// Get destination folder
	destDir := s.GetDefaultOutputDirectory(inputDir)

	// Start Archive
	filename, _ := archive.CreateZipTo(inputDir, destDir)
	err = archive.RenameZip(filename, archive.UseDefaultWrap())
	if err != nil {
		fmt.Printf("error when archive: %v\n", err)
		return err.Error()
	}
	return ""
}

// Save user input to history database.
// All comicinfo handling logic should be inside this function.
func (s *ComicService) saveToHistory(c *comicinfo.ComicInfo) error {
	// ==================== Tags ====================
	// Split the tags into slice of string by comma
	str := strings.Split(c.Tags, ",")
	err := store.AddTag(s.DB, str...)

	if err != nil {
		return err
	}

	// ========== For values supported by history pkg ============
	values := make([]store.HistoryVal, 0)

	// Split the genre into slice of string by comma
	values = append(values, store.SplitToHistoryVal(c.Genre, ",", definitions.CategoryGenre)...)

	// Split the writer into slice of string by comma
	values = append(values, store.SplitToHistoryVal(c.Writer, ",", definitions.CategoryWriter)...)

	// Split the publisher into slice of string by comma
	values = append(values, store.SplitToHistoryVal(c.Publisher, ",", definitions.CategoryPublisher)...)

	// Split the translator into slice of string by comma
	values = append(values, store.SplitToHistoryVal(c.Translator, ",", definitions.CategoryTranslator)...)

	// Entity: Characters, Teams, Locations
	values = append(values, store.SplitToHistoryVal(c.Characters, ",", definitions.CategoryCharacters)...)
	values = append(values, store.SplitToHistoryVal(c.Teams, ",", definitions.CategoryTeams)...)
	values = append(values, store.SplitToHistoryVal(c.Locations, ",", definitions.CategoryLocations)...)

	// ----------- INSERT ----------------
	return store.InsertMultiHistory(s.DB, values...)
}

// saveComicInfo exports the ComicInfo struct to ComicInfo.xml inside originalDir,
// creating or overwriting the file without modifying the history database.
//
// Both originalDir (MUST be absolute path) and c must be valid, otherwise an error is returned.
func (s *ComicService) saveComicInfo(originalDir string, c *comicinfo.ComicInfo) error {
	// Check parameter values
	if c == nil {
		return fmt.Errorf("comicinfo is nil value")
	}

	if originalDir == "" {
		return fmt.Errorf("empty folder path")
	}

	// Save ComicInfo.xml
	return comicinfo.Save(c, filepath.Join(originalDir, comicInfoFile))
}

// saveComicInfoWithHistory exports the ComicInfo struct to ComicInfo.xml inside originalDir
// and saves its metadata to the history database.
//
// Both originalDir (MUST be absolute path) and c must be valid, otherwise an error is returned.
//
// History database errors are logged and do not cause this function to return an error.
func (s *ComicService) saveComicInfoWithHistory(originalDir string, c *comicinfo.ComicInfo) error {
	err := s.saveComicInfo(originalDir, c)
	if err != nil {
		return err
	}

	// Write to database
	err = s.saveToHistory(c)
	if err != nil {
		// This is consider as additional part, consider no error here
		log.Error().Err(err).Msg("Failed to save history data.")
	}

	return nil
}

// API for export comicinfo to original directory.
//
// If the process success, then function will output empty string.
// Otherwise, function will return the reason for error.
func (s *ComicService) ExportXML(originalDir string, c *comicinfo.ComicInfo) (errorMsg string) {
	err := s.saveComicInfoWithHistory(originalDir, c)
	if err != nil {
		return err.Error()
	}

	return ""
}

// Export the .cbz (contains images & comicInfo) file ONLY to destination.
//
// If the process success, then function will output empty string.
// Otherwise, function will return the reason for error.
//
// Both input directory and output directory MUST be absolute paths.
func (s *ComicService) ExportCbzOnly(inputDir string, exportDir string, c *comicinfo.ComicInfo) (errMsg string) {
	return s.exportCbz(inputDir, exportDir, c, archive.NoWrap())
}

// Export the .cbz (contains images & comicInfo) file to destination,
// wrapped with folder name that same as .cbz base filename.
//
// If the process success, then function will output empty string.
// Otherwise, function will return the reason for error.
//
// Both input directory and output directory MUST be absolute paths.
func (s *ComicService) ExportCbzWithDefaultWrap(inputDir string, exportDir string, c *comicinfo.ComicInfo) (errMsg string) {
	return s.exportCbz(inputDir, exportDir, c, archive.UseDefaultWrap())
}

// Export the .cbz (contains images & comicInfo) file to destination,
// wrapped with folder name specified by user.
//
// If the process success, then function will output empty string.
// Otherwise, function will return the reason for error.
//
// Both input directory and output directory MUST be absolute paths.
func (s *ComicService) ExportCbzWithWrap(inputDir string, exportDir string, wrapFolder string, c *comicinfo.ComicInfo) (errMsg string) {
	return s.exportCbz(inputDir, exportDir, c, archive.UseCustomWrap(wrapFolder))
}

// Core function to export a .cbz file with comicinfo file.
func (s *ComicService) exportCbz(inputDir string, exportDir string, c *comicinfo.ComicInfo, opt archive.RenameOption) (errMsg string) {
	// Reset last export path
	s.lastExportedComic = ""

	// Check parameters first
	if _, err := os.Stat(inputDir); os.IsNotExist(err) {
		return "input directory does not exist"
	}

	if c == nil {
		return "empty comic info"
	}

	// Save ComicInfo.xml
	err := s.saveComicInfoWithHistory(inputDir, c)
	if err != nil {
		return err.Error()
	}

	// Start Archive
	filename, err := archive.CreateZipTo(inputDir, exportDir)
	if err != nil {
		fmt.Printf("error when zip: %v\n", err)
		return err.Error()
	}
	fmt.Printf("Filename: %s\n", filename)

	// Depend on isWrap value, use different rename option
	err = archive.RenameZip(filename, opt)
	if err != nil {
		fmt.Printf("error when rename: %v\n", err)
		return err.Error()
	}

	// Mark last successful export path
	s.lastExportedComic = inputDir
	return ""
}

// Run soft delete process,
// which will move the last exported comic folder to trash bin in config file.
//
// This function only effect when one export function is run successfully.
// If trash bin is not defined, then error will be returned.
func (s *ComicService) RunSoftDelete() (errMsg string) {
	// Ensure config exist
	if s.cfg == nil {
		return "config is corrupted"
	}

	// Ensure last exported path is not empty
	if s.lastExportedComic == "" {
		return "no last exported path"
	}

	// Ensure soft delete is allowed
	trashBin := s.cfg.TrashBin.Path
	if trashBin == "" {
		return "soft delete is not allowed"
	}

	// Run soft delete
	err := archive.SoftDeleteComic(s.lastExportedComic, trashBin)
	if err != nil {
		return err.Error()
	}
	return ""
}

// SuggestCustomWrapFolderName will suggest a folder name for the custom wrap folder.
//
// If any failure occurs during suggestion, it will use the basename of the folder instead.
func (s *ComicService) SuggestCustomWrapFolderName(originalDir string) string {
	if originalDir == "" {
		return ""
	}

	// Basename
	base := filepath.Base(originalDir)

	// Run pruner for unwanted words
	p := dirprune.New(s.DB)

	result, err := p.Prune(base)
	if err != nil {
		log.Warn().
			Err(err).
			Str("dir", base).
			Msg("failed to prune custom wrap folder name, falling back to basename")
		return base
	}

	if result == "" {
		return base
	}

	return result
}
