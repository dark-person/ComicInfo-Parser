package formatter

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	f := New()

	assert.NotNil(t, f)
	assert.Empty(t, f.rules)
	assert.Equal(t, "  [Raw]  Title  ", f.Format("  [Raw]  Title  "))
}

func TestAddRules(t *testing.T) {
	t.Run("applies rules in order", func(t *testing.T) {
		f := New()
		f.AddRules(
			func(s string) string { return s + "-first" },
			func(s string) string { return s + "-second" },
		)

		assert.Equal(t, "base-first-second", f.Format("base"))
	})

	t.Run("appends rules across multiple calls", func(t *testing.T) {
		f := New()
		f.AddRules(NormalizeBrackets)
		f.AddRules(NoDuplicateSpaceAndTrim)

		assert.Equal(t, "[Tag] Title", f.Format("  【Tag】   Title  "))
	})

	t.Run("panics when first rule is nil", func(t *testing.T) {
		f := New()

		assert.PanicsWithValue(t, "nil rule is passing", func() {
			f.AddRules(nil)
		})
	})

	t.Run("nil others rule", func(t *testing.T) {
		f := New()

		assert.PanicsWithValue(t, "nil rule is passing", func() {
			f.AddRules(NormalizeBrackets, nil, Trim)
		})
		assert.Empty(t, f.rules)
	})
}

func TestDefault(t *testing.T) {
	f := Default()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "empty string",
			input: "",
			want:  "",
		},
		{
			name:  "whitespace only",
			input: "   \t\n  ",
			want:  "",
		},
		{
			name:  "only empty brackets",
			input: "【】［］() [   ]",
			want:  "",
		},
		{
			name:  "already formatted",
			input: "[Author] Title (2024)",
			want:  "[Author] Title (2024)",
		},
		{
			name:  "normalizes CJK and fullwidth brackets with spacing",
			input: "  【Author】［Group］Title(v01)  ",
			want:  "[Author] [Group] Title (v01)",
		},
		{
			name:  "joins nested closing brackets",
			input: "[Author (Alias)]Title",
			want:  "[Author (Alias)] Title",
		},
		{
			name:  "joins nested closing brackets with multiple spaces between them",
			input: "[Author (Alias)  ]Title",
			want:  "[Author (Alias)] Title",
		},
		{
			name:  "removes single spaces around fullwidth bar",
			input: "Title ｜ Subtitle",
			want:  "Title｜Subtitle",
		},
		{
			name:  "removes multiple spaces around fullwidth bar",
			input: "Title   ｜   Subtitle",
			want:  "Title｜Subtitle",
		},
		{
			name:  "removes single space inserted after closing paren before fullwidth bar",
			input: "Title (Alt)｜Subtitle",
			want:  "Title (Alt)｜Subtitle",
		},
		{
			name:  "removes single space inserted after closing square bracket before fullwidth bar",
			input: "[Author]｜Title",
			want:  "[Author]｜Title",
		},
		{
			name:  "removes spaces around fullwidth bar when closing paren already had a space",
			input: "Title (Alt) ｜ Subtitle",
			want:  "Title (Alt)｜Subtitle",
		},
		{
			name:  "preserves ASCII pipe with surrounding spaces",
			input: "Title | Subtitle",
			want:  "Title | Subtitle",
		},
		{
			name:  "collapses duplicate whitespace and trims",
			input: " \t [Author]   Title \n [Tag] \t ",
			want:  "[Author] Title [Tag]",
		},
		{
			name:  "combined real-world folder name",
			input: "【Circle (Artist)】Title(CH)｜Subtitle［DL］",
			want:  "[Circle (Artist)] Title (CH)｜Subtitle [DL]",
		},
		{
			name:  "combined real-world folder name with wave dashes and empty brackets",
			input: "【Circle】Title〜Extra～［］｜  (2024)",
			want:  "[Circle] Title~Extra~｜(2024)",
		},
		{
			name:  "removes empty brackets and trims trailing space",
			input: "  Title 【】 (   )  ",
			want:  "Title",
		},
		{
			name:  "removes leading empty brackets before content",
			input: "【】 ( ) [Author] Title",
			want:  "[Author] Title",
		},
		{
			name:  "removes empty brackets containing tabs and newlines",
			input: "Title [\t\n] ［   ］ Subtitle",
			want:  "Title Subtitle",
		},
		{
			name:  "removes empty square and round brackets",
			input: "Title[]()",
			want:  "Title",
		},
		{
			name:  "collapses double space after removing middle empty brackets",
			input: "Title [] Subtitle",
			want:  "Title Subtitle",
		},
		{
			name:  "removes space before fullwidth bar after removing empty brackets",
			input: "Title []｜Subtitle",
			want:  "Title｜Subtitle",
		},
		{
			name:  "removes space after fullwidth bar after removing empty brackets",
			input: "Title｜[]Subtitle",
			want:  "Title｜Subtitle",
		},
		{
			name:  "trims space after nested empty bracket",
			input: "Title [Group ()] Subtitle",
			want:  "Title [Group] Subtitle",
		},
		{
			name:  "trims space before tag after empty bracket",
			input: "[() Tag]",
			want:  "[Tag]",
		},
		{
			name:  "normalizes wave dashes",
			input: "Title〜Part 1～2",
			want:  "Title~Part 1~2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, f.Format(tt.input))
		})
	}
}
