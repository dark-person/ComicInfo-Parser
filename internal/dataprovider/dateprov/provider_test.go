package dateprov

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dark-person/comicinfo-parser/internal/comicinfo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// createComicDir will create an comic directory,
// include one image `page1.jpg`, and files that included in filenames.
func createComicDir(t *testing.T, filenames ...string) string {
	t.Helper()
	dir := t.TempDir()

	// Create at least 1 image as valid comic folder
	require.NoError(t, os.WriteFile(filepath.Join(dir, "page1.jpg"), nil, 0644))

	// Create files
	for _, name := range filenames {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), nil, 0644))
	}
	return dir
}

func TestIsValidDateFormat_Valid(t *testing.T) {
	tests := []struct {
		name    string
		dateStr string
	}{
		// Valid yyyyMMdd
		{name: "valid yyyyMMdd", dateStr: "20240115"},
		{name: "valid yyyyMMdd leap year", dateStr: "20200229"},
		{name: "valid yyyyMMdd year boundary", dateStr: "19991231"},
		{name: "valid yyyyMMdd min date", dateStr: "00010101"},

		// Valid yyyyMM
		{name: "valid yyyyMM", dateStr: "202401"},
		{name: "valid yyyyMM dec", dateStr: "202412"},
		{name: "valid yyyyMM jun", dateStr: "199906"},

		// Valid yyyy
		{name: "valid yyyy", dateStr: "2024"},
		{name: "valid yyyy 1999", dateStr: "1999"},
		{name: "valid yyyy 0000", dateStr: "0000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.True(t, isValidDateFormat(tt.dateStr))
		})
	}
}

func TestIsValidDateFormat_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		dateStr string
	}{
		// Invalid lengths
		{name: "empty string", dateStr: ""},
		{name: "length 3", dateStr: "202"},
		{name: "length 5", dateStr: "20241"},
		{name: "length 7", dateStr: "2024011"},
		{name: "length 9", dateStr: "202401151"},

		// Invalid yyyyMMdd
		{name: "yyyyMMdd month 00", dateStr: "20240015"},
		{name: "yyyyMMdd month 13", dateStr: "20241315"},
		{name: "yyyyMMdd day 00", dateStr: "20240100"},
		{name: "yyyyMMdd day 32", dateStr: "20240132"},
		{name: "yyyyMMdd non-leap feb 29", dateStr: "20230229"},
		{name: "yyyyMMdd feb 30", dateStr: "20240230"},
		{name: "yyyyMMdd apr 31", dateStr: "20240431"},
		{name: "yyyyMMdd non-numeric", dateStr: "2024abcd"},
		{name: "yyyyMMdd with hyphen", dateStr: "2024-011"},
		{name: "yyyyMMdd with leading space", dateStr: " 2024011"},
		{name: "yyyyMMdd with trailing space", dateStr: "2024011 "},

		// Invalid yyyyMM
		{name: "yyyyMM month 00", dateStr: "202400"},
		{name: "yyyyMM month 13", dateStr: "202413"},
		{name: "yyyyMM non-numeric", dateStr: "2024ab"},
		{name: "yyyyMM with hyphen", dateStr: "2024-1"},
		{name: "yyyyMM with leading space", dateStr: " 20240"},

		// Invalid yyyy
		{name: "yyyy non-numeric", dateStr: "202a"},
		{name: "yyyy letters", dateStr: "abcd"},
		{name: "yyyy negative sign", dateStr: "-202"},
		{name: "yyyy with leading space", dateStr: " 202"},
		{name: "yyyy with trailing space", dateStr: "202 "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.False(t, isValidDateFormat(tt.dateStr))
		})
	}
}

func TestParseDate_Valid(t *testing.T) {
	tests := []struct {
		name       string
		dateStr    string
		wantTime   time.Time
		wantFormat dateFormat
	}{
		// Valid yyyyMMdd
		{
			name:       "valid yyyyMMdd",
			dateStr:    "20240115",
			wantTime:   time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			wantFormat: formatYearMonthDay,
		},
		{
			name:       "valid yyyyMMdd leap year",
			dateStr:    "20200229",
			wantTime:   time.Date(2020, 2, 29, 0, 0, 0, 0, time.UTC),
			wantFormat: formatYearMonthDay,
		},
		{
			name:       "valid yyyyMMdd year boundary",
			dateStr:    "19991231",
			wantTime:   time.Date(1999, 12, 31, 0, 0, 0, 0, time.UTC),
			wantFormat: formatYearMonthDay,
		},
		{
			name:       "valid yyyyMMdd min date",
			dateStr:    "00010101",
			wantTime:   time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC),
			wantFormat: formatYearMonthDay,
		},

		// Valid yyyyMM
		{
			name:       "valid yyyyMM",
			dateStr:    "202401",
			wantTime:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			wantFormat: formatYearMonth,
		},
		{
			name:       "valid yyyyMM dec",
			dateStr:    "202412",
			wantTime:   time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC),
			wantFormat: formatYearMonth,
		},

		// Valid yyyy
		{
			name:       "valid yyyy",
			dateStr:    "2024",
			wantTime:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			wantFormat: formatYear,
		},
		{
			name:       "valid yyyy 0000",
			dateStr:    "0000",
			wantTime:   time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC),
			wantFormat: formatYear,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotTime, gotFormat := parseDate(tt.dateStr)
			assert.Equal(t, tt.wantFormat, gotFormat)
			assert.Equal(t, tt.wantTime, gotTime)
		})
	}
}

func TestParseDate_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		dateStr string
	}{
		// Invalid lengths
		{name: "empty string", dateStr: ""},
		{name: "length 3", dateStr: "202"},
		{name: "length 5", dateStr: "20241"},
		{name: "length 7", dateStr: "2024011"},
		{name: "length 9", dateStr: "202401151"},

		// Invalid yyyyMMdd
		{name: "yyyyMMdd month 00", dateStr: "20240015"},
		{name: "yyyyMMdd month 13", dateStr: "20241315"},
		{name: "yyyyMMdd day 00", dateStr: "20240100"},
		{name: "yyyyMMdd day 32", dateStr: "20240132"},
		{name: "yyyyMMdd non-leap feb 29", dateStr: "20230229"},
		{name: "yyyyMMdd apr 31", dateStr: "20240431"},
		{name: "yyyyMMdd non-numeric", dateStr: "2024abcd"},
		{name: "yyyyMMdd with hyphen", dateStr: "2024-011"},

		// Invalid yyyyMM
		{name: "yyyyMM month 00", dateStr: "202400"},
		{name: "yyyyMM month 13", dateStr: "202413"},
		{name: "yyyyMM non-numeric", dateStr: "2024ab"},
		{name: "yyyyMM with hyphen", dateStr: "2024-1"},

		// Invalid yyyy
		{name: "yyyy non-numeric", dateStr: "202a"},
		{name: "yyyy letters", dateStr: "abcd"},
		{name: "yyyy negative sign", dateStr: "-202"},
		{name: "yyyy with leading space", dateStr: " 202"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotTime, gotFormat := parseDate(tt.dateStr)
			assert.Equal(t, formatNone, gotFormat)
			assert.Equal(t, time.Time{}, gotTime)
		})
	}
}

func TestFill(t *testing.T) {
	t.Run("yyyyMMdd date file", func(t *testing.T) {
		dir := createComicDir(t, "20240115")
		info := comicinfo.New()

		got, err := New(dir).Fill(&info)
		assert.NoError(t, err)
		assert.Equal(t, 2024, got.Year)
		assert.Equal(t, 1, got.Month)
		assert.Equal(t, 15, got.Day)
	})

	t.Run("yyyyMM date file", func(t *testing.T) {
		dir := createComicDir(t, "202405")
		info := comicinfo.New()

		got, err := New(dir).Fill(&info)
		assert.NoError(t, err)
		assert.Equal(t, 2024, got.Year)
		assert.Equal(t, 5, got.Month)
		assert.Equal(t, 0, got.Day)
	})

	t.Run("yyyy date file", func(t *testing.T) {
		dir := createComicDir(t, "2024")
		info := comicinfo.New()

		got, err := New(dir).Fill(&info)
		assert.NoError(t, err)
		assert.Equal(t, 2024, got.Year)
		assert.Equal(t, 0, got.Month)
		assert.Equal(t, 0, got.Day)
	})

	t.Run("invalid date file with extension", func(t *testing.T) {
		dir := createComicDir(t, "20240115.txt")
		info := comicinfo.New()

		got, err := New(dir).Fill(&info)
		assert.NoError(t, err)
		assert.Equal(t, 0, got.Year)
		assert.Equal(t, 0, got.Month)
		assert.Equal(t, 0, got.Day)
	})

	t.Run("multiple date files", func(t *testing.T) {
		dir := createComicDir(t, "20240115", "20240220")
		info := comicinfo.New()

		got, err := New(dir).Fill(&info)
		assert.NoError(t, err)
		assert.Equal(t, 0, got.Year)
		assert.Equal(t, 0, got.Month)
		assert.Equal(t, 0, got.Day)
	})

	t.Run("non-comic folder", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "20240115"), nil, 0644))
		info := comicinfo.New()

		got, err := New(dir).Fill(&info)
		assert.NoError(t, err)
		assert.Equal(t, 0, got.Year)
		assert.Equal(t, 0, got.Month)
		assert.Equal(t, 0, got.Day)
	})

	t.Run("non-existent folder", func(t *testing.T) {
		info := comicinfo.New()

		_, err := New(filepath.Join(t.TempDir(), "missing")).Fill(&info)
		assert.Error(t, err)
	})
}
