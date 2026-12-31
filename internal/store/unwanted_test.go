package store

import (
	"testing"

	"github.com/dark-person/lazydb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// checkUnwantedWordRowCount
// returns the number of rows matching word in unwanted_folder_words,
// or -1 if fails.
func checkUnwantedWordRowCount(db *lazydb.LazyDB, word string) (int, error) {
	rows, err := db.Query("SELECT COUNT(*) FROM unwanted_folder_words WHERE word = ?", word)
	if err != nil {
		return -1, err
	}
	defer rows.Close()

	var count int
	for rows.Next() {
		if err := rows.Scan(&count); err != nil {
			return -1, err
		}
	}

	return count, rows.Err()
}

func TestFindAllUnwantedWords(t *testing.T) {
	dir := t.TempDir()

	// Database with sample unwanted words inserted out of alphabetical order
	db, err := getLazyDB(dir, "unwanted_get.db")
	require.NoError(t, err)
	defer db.Close()

	_, err = db.Exec(`INSERT INTO unwanted_folder_words (word) VALUES ('zeta'), ('alpha'), ('middle')`)
	require.NoError(t, err)

	// Empty database
	empty, err := getLazyDB(dir, "unwanted_get_empty.db")
	require.NoError(t, err)
	defer empty.Close()

	// ----------------------------------------------------

	t.Run("valid", func(t *testing.T) {
		got, err := FindAllUnwantedWords(db)
		assert.NoError(t, err)
		assert.Equal(t, []string{"alpha", "middle", "zeta"}, got)
	})

	t.Run("empty-table", func(t *testing.T) {
		got, err := FindAllUnwantedWords(empty)
		assert.NoError(t, err)
		assert.Equal(t, []string{}, got)
	})

	t.Run("nil database", func(t *testing.T) {
		got, err := FindAllUnwantedWords(nil)
		assert.ErrorIs(t, err, ErrDatabaseNil)
		assert.Equal(t, []string{}, got)
	})
}

func TestInsertUnwantedWord(t *testing.T) {
	dir := t.TempDir()

	db, err := getLazyDB(dir, "unwanted_insert.db")
	require.NoError(t, err)
	defer db.Close()

	// ----------------------------------------------------

	t.Run("valid", func(t *testing.T) {
		err := InsertUnwantedWord(db, "sample")
		assert.NoError(t, err)

		count, err := checkUnwantedWordRowCount(db, "sample")
		require.NoError(t, err)
		assert.Equal(t, 1, count)
	})

	t.Run("duplicate", func(t *testing.T) {
		err := InsertUnwantedWord(db, "sample")
		assert.Error(t, err)
	})

	t.Run("nil database", func(t *testing.T) {
		err := InsertUnwantedWord(nil, "sample")
		assert.ErrorIs(t, err, ErrDatabaseNil)
	})
}

func TestDeleteUnwantedWord(t *testing.T) {
	dir := t.TempDir()

	db, err := getLazyDB(dir, "unwanted_delete.db")
	require.NoError(t, err)
	defer db.Close()

	_, err = db.Exec(`INSERT INTO unwanted_folder_words (word) VALUES ('keep'), ('remove')`)
	require.NoError(t, err)

	// ----------------------------------------------------

	t.Run("valid", func(t *testing.T) {
		err := DeleteUnwantedWord(db, "remove")
		assert.NoError(t, err)

		words, err := FindAllUnwantedWords(db)
		require.NoError(t, err)
		assert.Equal(t, []string{"keep"}, words)
	})

	t.Run("missing-word", func(t *testing.T) {
		err := DeleteUnwantedWord(db, "missing")
		assert.NoError(t, err)
	})

	t.Run("nil database", func(t *testing.T) {
		err := DeleteUnwantedWord(nil, "keep")
		assert.ErrorIs(t, err, ErrDatabaseNil)
	})
}
