package dirprune

import (
	"cmp"
	"path/filepath"
	"slices"
	"strings"

	"github.com/dark-person/comicinfo-parser/internal/plugins/formatter"
	"github.com/dark-person/comicinfo-parser/internal/store"
	"github.com/dark-person/lazydb"
)

// FolderNamePruner removes unwanted words configured by the user (stored in the database).
//
// Example:
//
//	p := dirprune.New(db)
//	// Assuming "DRAFT" and "TEMP" are stored in the database:
//	clean, err := p.Prune("Project  DRAFT   2026  TEMP") // "Project 2026", nil
type FolderNamePruner struct {
	database *lazydb.LazyDB
}

// New creates a FolderNamePruner backed by db.
//
// The database connection should be ready before calling [FolderNamePruner.Prune].
func New(db *lazydb.LazyDB) *FolderNamePruner {
	return &FolderNamePruner{database: db}
}

// Prune removes all unwanted words loaded from the database from basename and
// applies minimal formatting rules.
//
// Unwanted words are detected by case-sensitive matching.
//
// This function assumes basename will be passed.
// Any full path will automatically be converted to basename.
//
// Example when unwanted words are "DRAFT" and "TEMP":
//
//	output, err := p.Prune("Project  DRAFT   2026  TEMP") // "Project 2026", nil
func (p *FolderNamePruner) Prune(basename string) (string, error) {
	// Skip empty string
	if basename == "" {
		return "", nil
	}

	// Ensure given parameter is actually basename before process
	result := filepath.Base(basename)

	// Load words from database
	words, err := store.FindAllUnwantedWords(p.database)
	if err != nil {
		return "", err
	}

	// Sort words so longer words are removed first,
	// preventing shorter substrings from breaking longer matches
	slices.SortStableFunc(words, func(a, b string) int {
		return cmp.Compare(len(b), len(a))
	})

	// Remove words in order
	for _, word := range words {
		if word == "" {
			continue
		}
		result = strings.ReplaceAll(result, word, "")
	}

	// Perform tidying with minimal formatter rules
	f := formatter.New()
	f.AddRules(
		// Remove duplicate space
		formatter.NoDuplicateSpaceAndTrim,

		// Remove empty brackets
		formatter.NoEmptyBrackets,
		formatter.NoDuplicateSpaceAndTrim,
	)

	return f.Format(result), nil
}
