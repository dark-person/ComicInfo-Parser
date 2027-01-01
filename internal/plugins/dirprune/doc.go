// Package dirprune cleans directory basenames by removing database-configured
// unwanted words and applying minimal formatting rules.
//
// # Behavior
//
// Pruning a folder name runs in two stages:
//
//  1. Word removal: remove unwanted words loaded from the configured database.
//  2. Tidying: applies minimal formatter rules for space tidying, etc.
//
// # Basic Usage
//
// Initialize a [FolderNamePruner] with a connected database, then pass folder
// basenames to [FolderNamePruner.Prune]:
//
//	p := dirprune.New(db)
//
//	// Assuming "DRAFT" and "TEMP" are stored in the database:
//	clean, err := p.Prune("Project  DRAFT   2026  TEMP")
//	// Output: "Project 2026", nil
//
// # Scope
//
// This package performs string transformation only and does not read or rename
// directories on the filesystem.
package dirprune
