package services

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/dark-person/comicinfo-parser/internal/assets"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// createTestServiceForUnwantedWords creates a ComicService,
// backed by temporary database and registers cleanup to close the connection.
func createTestServiceForUnwantedWords(t *testing.T) *ComicService {
	t.Helper()

	db := assets.DefaultDB(filepath.Join(t.TempDir(), "unwanted_service.db"))
	require.NoError(t, db.Connect())
	t.Cleanup(func() {
		_ = db.Close()
	})

	_, err := db.Migrate()
	require.NoError(t, err)

	return NewComicServiceWithDefaultConfig(db)
}

func TestUnwantedWordsServiceCRUD(t *testing.T) {
	service := createTestServiceForUnwantedWords(t)

	// Empty initially
	resp := service.FindAllUnwantedWords()
	assert.Empty(t, resp.ErrorMsg)
	assert.Equal(t, []string{}, resp.UnwantedWords)

	// Insert words
	assert.Empty(t, service.InsertUnwantedWord("beta"))
	assert.Empty(t, service.InsertUnwantedWord("alpha"))

	resp = service.FindAllUnwantedWords()
	assert.Empty(t, resp.ErrorMsg)
	assert.Equal(t, []string{"alpha", "beta"}, resp.UnwantedWords)

	// Duplicate insert returns error message
	assert.NotEmpty(t, service.InsertUnwantedWord("alpha"))

	// Delete word
	assert.Empty(t, service.DeleteUnwantedWord("alpha"))

	resp = service.FindAllUnwantedWords()
	assert.Empty(t, resp.ErrorMsg)
	assert.Equal(t, []string{"beta"}, resp.UnwantedWords)
}

func TestInvalidServiceUnwantedWords(t *testing.T) {
	service := &ComicService{}

	resp := service.FindAllUnwantedWords()
	assert.Nil(t, resp.UnwantedWords)
	assert.NotEmpty(t, resp.ErrorMsg)

	assert.NotEmpty(t, service.InsertUnwantedWord("word"))
	assert.NotEmpty(t, service.DeleteUnwantedWord("word"))
}

func TestToUnwantedWordsResp(t *testing.T) {
	assert.Equal(t,
		UnwantedWordsResp{UnwantedWords: []string{"a", "b"}, ErrorMsg: ""},
		toUnwantedWordsResp([]string{"a", "b"}, nil))

	assert.Equal(t,
		UnwantedWordsResp{UnwantedWords: nil, ErrorMsg: "boom"},
		toUnwantedWordsResp([]string{"a"}, errors.New("boom")))
}
