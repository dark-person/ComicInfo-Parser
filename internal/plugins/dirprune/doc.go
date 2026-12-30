// Package dirprune cleans directory basenames by removing database-configured
// words and perform minimum formatting to it.
//
// # Behavior
//
// Pruning a folder name runs in two stages:
//
//  1. Word removal: strips unwanted words loaded from the configured database.
//  2. Tidying: collapses duplicate spaces into a single space and trims
//     leading and trailing whitespace.
//
// # Basic Usage
//
// Initialize a [Pruner] with your database word source, then pass folder
// basenames to [Pruner.Prune]:
//
//	p, err := dirprune.New(ctx, db)
//	if err != nil {
//		return err
//	}
//
//	// Assuming "DRAFT" and "TEMP" are loaded from the database:
//	clean := p.Prune("Project  DRAFT   2026  TEMP")
//	// Output: "Project 2026"
//
// # Scope
//
// This package performs string transformation only and does not read or rename
// directories on the filesystem.
package dirprune
