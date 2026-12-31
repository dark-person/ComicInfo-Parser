-- New table for unwanted folder words
CREATE TABLE unwanted_folder_words (
    word TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- SQLite version
PRAGMA user_version = 7;