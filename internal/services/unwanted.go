package services

import (
	"strings"

	"github.com/dark-person/comicinfo-parser/internal/store"
)

// UnwantedWordsResp represents the response payload sent to the frontend
// containing unwanted folder words or an error message if retrieval fails.
type UnwantedWordsResp struct {
	UnwantedWords []string `json:"UnwantedWords"`
	ErrorMsg      string   `json:"ErrorMsg"`
}

// FindAllUnwantedWords retrieves all unwanted folder words from the database,
// ordered alphabetically.
//
// On failure, UnwantedWords is nil and ErrorMsg contains the error message.
func (s *ComicService) FindAllUnwantedWords() UnwantedWordsResp {
	words, err := store.FindAllUnwantedWords(s.DB)
	return toUnwantedWordsResp(words, err)
}

// InsertUnwantedWord adds a new unwanted folder word to the database.
//
// Returns an empty string on success, or an error message if any.
func (s *ComicService) InsertUnwantedWord(word string) string {
	if strings.TrimSpace(word) == "" {
		return "word cannot be empty"
	}

	err := store.InsertUnwantedWord(s.DB, word)
	if err != nil {
		return err.Error()
	} else {
		return ""
	}
}

// DeleteUnwantedWord removes the specified unwanted folder word from the database.
//
// Returns an empty string on success, or an error message if the database delete fails.
func (s *ComicService) DeleteUnwantedWord(word string) string {
	err := store.DeleteUnwantedWord(s.DB, word)
	if err != nil {
		return err.Error()
	} else {
		return ""
	}
}

// toUnwantedWordsResp converts a word list and error into an UnwantedWordsResp automatically.
// This function improve code readability.
func toUnwantedWordsResp(list []string, err error) UnwantedWordsResp {
	if err != nil {
		return UnwantedWordsResp{nil, err.Error()}
	}
	return UnwantedWordsResp{list, ""}
}
