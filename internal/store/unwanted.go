package store

import "github.com/dark-person/lazydb"

// FindAllUnwantedWords retrieves all unwanted folder words from the database,
// ordered alphabetically by word.
//
// Return slice for retreive words, never nil.
func FindAllUnwantedWords(db *lazydb.LazyDB) ([]string, error) {
	// Prevent nil database
	if db == nil {
		return []string{}, ErrDatabaseNil
	}

	// Execute query
	rows, err := db.Query(`SELECT word FROM unwanted_folder_words ORDER BY word`)
	if err != nil {
		return []string{}, err
	}
	defer rows.Close()

	// Load query result
	list := make([]string, 0)
	for rows.Next() {
		var word string

		err := rows.Scan(&word)
		if err != nil {
			return []string{}, err
		}

		list = append(list, word)
	}

	return list, nil
}

// InsertUnwantedWord inserts a new unwanted folder word into the database.
func InsertUnwantedWord(db *lazydb.LazyDB, word string) error {
	// Prevent nil database
	if db == nil {
		return ErrDatabaseNil
	}

	_, err := db.Exec("INSERT INTO unwanted_folder_words (word) VALUES (?)", word)
	return err
}

// DeleteUnwantedWord deletes the specified unwanted folder word from the database.
func DeleteUnwantedWord(db *lazydb.LazyDB, word string) error {
	// Prevent nil database
	if db == nil {
		return ErrDatabaseNil
	}

	_, err := db.Exec("DELETE FROM unwanted_folder_words WHERE word = ?", word)
	return err
}
