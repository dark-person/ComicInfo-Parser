package dirprune

import (
	"path/filepath"

	"github.com/dark-person/comicinfo-parser/internal/plugins/formatter"
	"github.com/dark-person/lazydb"
)

// Pruner for remove unwanted word configured by user (which stored in database).
//
// Quick example is like:
//
//	p := dirprune.New(db)
//	// Assuming "DRAFT" and "TEMP" are loaded from the database:
//	clean := p.Prune("Project  DRAFT   2026  TEMP") // Output: "Project 2026"
type FolderNamePruner struct {
	database *lazydb.LazyDB
}

// New will create a FolderNamePruner. Database connection should be ready before creation of pruner.
func New(db *lazydb.LazyDB) *FolderNamePruner {
	return &FolderNamePruner{database: db}
}

// Prune will remove unwanted word stored in database, and apply minimum formatting to it.
//
// An quick example for pruner when unwanted words is "DRAFT" and "TEMP":
//
//	output, _ := p.Prune("Project  DRAFT   2026  TEMP") // "Project 2026"
func (p *FolderNamePruner) Prune(basename string) (string, error) {
	//TODO: Impl this function
	var result string

	// Ensure given parameter is actually basename before process
	result = filepath.Base(basename)

	// Load words from database

	// Remove selected words

	// Perform tidy by minimum formatter rules
	f := formatter.New()
	f.AddRules(
		formatter.NoDuplicateSpaceAndTrim,
		formatter.NoEmptyBrackets,
	)

	return f.Format(result), nil
}
