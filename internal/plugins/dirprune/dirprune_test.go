package dirprune

import (
	"path/filepath"
	"testing"

	"github.com/dark-person/comicinfo-parser/internal/assets"
	"github.com/dark-person/comicinfo-parser/internal/store"
	"github.com/dark-person/lazydb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestDB(t *testing.T, filename string, words ...string) *lazydb.LazyDB {
	t.Helper()

	db := assets.DefaultDB(filepath.Join(t.TempDir(), filename))
	require.NoError(t, db.Connect())

	_, err := db.Migrate()
	require.NoError(t, err)

	for _, w := range words {
		require.NoError(t, store.InsertUnwantedWord(db, w))
	}

	t.Cleanup(func() {
		_ = db.Close()
	})

	return db
}

func TestNew(t *testing.T) {
	db := newTestDB(t, "new.db")
	p := New(db)

	assert.NotNil(t, p)
	assert.Same(t, db, p.database)
}

func TestPrune(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		db := newTestDB(t, "basic.db", "DRAFT", "TEMP")
		p := New(db)

		got, err := p.Prune("Project  DRAFT   2026  TEMP")
		assert.NoError(t, err)
		assert.Equal(t, "Project 2026", got)
	})

	t.Run("empty string", func(t *testing.T) {
		db := newTestDB(t, "empty_string.db", "DRAFT", "TEMP")
		p := New(db)

		got, err := p.Prune("")
		assert.NoError(t, err)
		assert.Equal(t, "", got)
	})

	t.Run("longer words", func(t *testing.T) {
		db := newTestDB(t, "longer_first.db", "DRAFT", "DRAFT_FINAL")
		p := New(db)

		got, err := p.Prune("Project DRAFT_FINAL 2026")
		assert.NoError(t, err)
		assert.Equal(t, "Project 2026", got)
	})

	t.Run("full path", func(t *testing.T) {
		db := newTestDB(t, "basename.db", "DRAFT")
		p := New(db)

		input := filepath.Join("parent", "DRAFT", "Project DRAFT 2026")
		got, err := p.Prune(input)
		assert.NoError(t, err)
		assert.Equal(t, "Project 2026", got)
	})

	t.Run("empty brackets", func(t *testing.T) {
		db := newTestDB(t, "brackets.db", "DRAFT", "TEMP")
		p := New(db)

		got, err := p.Prune("[DRAFT]  Title (TEMP) [ ] ()")
		assert.NoError(t, err)
		assert.Equal(t, "Title", got)
	})

	t.Run("repeated words", func(t *testing.T) {
		db := newTestDB(t, "repeat.db", "TEMP")
		p := New(db)

		got, err := p.Prune("TEMP Project TEMP 2026 TEMP")
		assert.NoError(t, err)
		assert.Equal(t, "Project 2026", got)
	})

	t.Run("empty word", func(t *testing.T) {
		db := newTestDB(t, "empty_word.db", "", "TEMP")
		p := New(db)

		got, err := p.Prune("Project TEMP 2026")
		assert.NoError(t, err)
		assert.Equal(t, "Project 2026", got)
	})

	t.Run("case sensitive", func(t *testing.T) {
		db := newTestDB(t, "case.db", "DRAFT")
		p := New(db)

		got, err := p.Prune("Project draft 2026")
		assert.NoError(t, err)
		assert.Equal(t, "Project draft 2026", got)
	})

	t.Run("empty table", func(t *testing.T) {
		db := newTestDB(t, "empty_table.db")
		p := New(db)

		got, err := p.Prune("  Project   []   2026  ( )  ")
		assert.NoError(t, err)
		assert.Equal(t, "Project 2026", got)
	})

	t.Run("full removal", func(t *testing.T) {
		db := newTestDB(t, "full_removal.db", "DRAFT")
		p := New(db)

		got, err := p.Prune("[DRAFT]")
		assert.NoError(t, err)
		assert.Equal(t, "", got)
	})

	t.Run("nil db", func(t *testing.T) {
		p := New(nil)

		got, err := p.Prune("Project DRAFT 2026")
		assert.ErrorIs(t, err, store.ErrDatabaseNil)
		assert.Empty(t, got)
	})

	t.Run("closed db", func(t *testing.T) {
		db := newTestDB(t, "closed.db", "DRAFT")
		require.NoError(t, db.Close())

		p := New(db)
		got, err := p.Prune("Project DRAFT 2026")
		assert.Error(t, err)
		assert.Empty(t, got)
	})
}
