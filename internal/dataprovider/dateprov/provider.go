package dateprov

import (
	"os"
	"path/filepath"
	"time"

	"github.com/dark-person/comicinfo-parser/internal/comicinfo"
	"github.com/dark-person/comicinfo-parser/internal/dataprovider"
	"github.com/dark-person/comicinfo-parser/internal/dircheck"
	"github.com/rs/zerolog/log"
)

// Comicinfo data provider that use some temporary file to fill comicinfo date details.
type DateFileProvider struct {
	folderPath string // Folder path of comic, in absolute path
}

var _ dataprovider.DataProvider = (*DateFileProvider)(nil)

// Create a new date file provider that use date file in folder to fill comicinfo details.
// Folder path SHOULD be absolute path for precise scan.
func New(folderPath string) *DateFileProvider {
	return &DateFileProvider{folderPath: folderPath}
}

func (p *DateFileProvider) Fill(input *comicinfo.ComicInfo) (*comicinfo.ComicInfo, error) {
	// Check if given folder is valid comicinfo folder
	isValid, err := dircheck.CheckIfComicFolder(p.folderPath)
	if err != nil {
		return input, err
	}

	if !isValid {
		return input, err
	}

	// List all files in given folder
	files, err := os.ReadDir(p.folderPath)
	if err != nil {
		return input, err
	}

	// Loop files to find any date file
	matched := make([]string, 0)

	for _, entry := range files {
		filename := entry.Name()

		// Find file with given pattern
		if filepath.Ext(filename) != "" {
			continue
		}

		// Send to matched if found
		if isValidDateFormat(filename) {
			matched = append(matched, filename)
		}
	}

	// Ensure only one date found is going to use
	if len(matched) == 0 {
		return input, nil
	}

	if len(matched) > 1 {
		log.Warn().Msg("More than one date file is found. Date file is ignored.")
		return input, nil
	}

	// Confirmed only one matched date file
	dateFile := matched[0]

	t, format := parseDate(dateFile)
	switch format {
	case formatNone:
		return input, nil // No valid date

	case formatYear:
		input.Year = t.Year()
		tryRemove(filepath.Join(p.folderPath, dateFile))
		return input, nil

	case formatYearMonth:
		input.Year = t.Year()
		input.Month = int(t.Month())
		tryRemove(filepath.Join(p.folderPath, dateFile))
		return input, nil

	case formatYearMonthDay:
		input.Year = t.Year()
		input.Month = int(t.Month())
		input.Day = t.Day()
		tryRemove(filepath.Join(p.folderPath, dateFile))
		return input, nil

	default:
		panic("Unknown format used.")
	}
}

// tryRemove will remove given path in file system. Any error during I/O will be log only to reduce impacts.
func tryRemove(path string) {
	err := os.Remove(path)
	if err != nil {
		log.Warn().
			Err(err).
			Str("path", path).
			Msg("Failed to delete date file.")
	}
}

// isValidDateFormat checks if the input string matches "yyyyMMdd", "yyyyMM", or "yyyy".
func isValidDateFormat(dateStr string) bool {
	// Check date string length
	if len(dateStr) != 8 && len(dateStr) != 6 && len(dateStr) != 4 {
		return false
	}

	var err error

	// Use time parse to check if yyyyMMdd
	_, err = time.Parse("20060102", dateStr)
	if err == nil {
		return true
	}

	// Use time parse to check if yyyyMM
	_, err = time.Parse("200601", dateStr)
	if err == nil {
		return true
	}

	// Use time parse to check if yyyy
	_, err = time.Parse("2006", dateStr)
	return err == nil
}

// parseDate will try to parse input string,
// and return parsed time if the input string matches "yyyyMMdd", "yyyyMM", or "yyyy".
//
// otherwise, it will return date format imply none foramt used.
func parseDate(dateStr string) (time.Time, dateFormat) {
	// Check date string length
	if len(dateStr) != 8 && len(dateStr) != 6 && len(dateStr) != 4 {
		return time.Time{}, formatNone
	}

	var t time.Time
	var err error

	// Use time parse to check if yyyyMMdd
	t, err = time.Parse("20060102", dateStr)
	if err == nil {
		return t, formatYearMonthDay
	}

	// Use time parse to check if yyyyMM
	t, err = time.Parse("200601", dateStr)
	if err == nil {
		return t, formatYearMonth
	}

	// Use time parse to check if yyyy
	t, err = time.Parse("2006", dateStr)
	if err == nil {
		return t, formatYear
	}

	return time.Time{}, formatNone
}
