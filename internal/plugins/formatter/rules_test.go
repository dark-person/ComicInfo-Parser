package formatter

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTrim(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "only whitespace", input: " \t\n ", want: ""},
		{name: "no surrounding whitespace", input: "Title", want: "Title"},
		{name: "trims leading and trailing spaces", input: "  Title  ", want: "Title"},
		{name: "trims mixed whitespace", input: "\t\n Title \t\n", want: "Title"},
		{name: "preserves internal spaces", input: "  Title   Subtitle  ", want: "Title   Subtitle"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Trim(tt.input))
		})
	}
}

func TestNoDuplicateSpace(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "only whitespace", input: " \t\n ", want: ""},
		{name: "single spaces unchanged", input: "a b c", want: "a b c"},
		{name: "collapses multiple spaces", input: "a   b     c", want: "a b c"},
		{name: "collapses mixed whitespace and trims", input: "  a\t\nb  c  ", want: "a b c"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, NoDuplicateSpaceAndTrim(tt.input))
		})
	}
}

func TestNoEmptyBrackets(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "no brackets", input: "Title", want: "Title"},
		{name: "removes empty square brackets", input: "Title[]", want: "Title"},
		{name: "removes empty round brackets", input: "Title()", want: "Title"},
		{name: "removes brackets containing a space", input: "Title[ ]()", want: "Title"},
		{name: "removes multiple empty brackets", input: "A[] B() C[ ] D( )", want: "A B C D"},
		{name: "preserves non-empty brackets", input: "Title[tag] (info)", want: "Title[tag] (info)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, NoEmptyBrackets(tt.input))
		})
	}
}

func TestSpaceBeforeOpenBracket(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "no brackets", input: "Title", want: "Title"},
		{name: "square bracket", input: "Title[Tag]", want: "Title [Tag]"},
		{name: "round bracket", input: "Title(2024)", want: "Title (2024)"},
		{name: "both brackets", input: "[A](B)", want: " [A] (B)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, SpaceBeforeOpenBracket(tt.input))
		})
	}
}

func TestSpaceAfterCloseBracket(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "no brackets", input: "Title", want: "Title"},
		{name: "square bracket", input: "[Tag]Title", want: "[Tag] Title"},
		{name: "round bracket", input: "(2024)Title", want: "(2024) Title"},
		{name: "nested closing brackets", input: "[A (B)]", want: "[A (B) ] "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, SpaceAfterCloseBracket(tt.input))
		})
	}
}

func TestJoinClosingBrackets(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "joins paren and square bracket", input: "(Author) ]", want: "(Author)]"},
		{name: "multiple occurrences", input: "[A (1) ] [B (2) ]", want: "[A (1)] [B (2)]"},
		{name: "leaves non-matching text unchanged", input: "(Author)] [Tag]", want: "(Author)] [Tag]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, JoinClosingBrackets(tt.input))
		})
	}
}

func TestNoSpaceAroundBar(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "no space around bar", input: "Title｜Subtitle", want: "Title｜Subtitle"},
		{name: "space before bar", input: "Title ｜Subtitle", want: "Title｜Subtitle"},
		{name: "space after bar", input: "Title｜ Subtitle", want: "Title｜Subtitle"},
		{name: "spaces on both sides", input: "Title ｜ Subtitle", want: "Title｜Subtitle"},
		{name: "does not affect ASCII pipe", input: "Title | Subtitle", want: "Title | Subtitle"},
		{name: "multiple occurrences", input: "A ｜ B ｜ C", want: "A｜B｜C"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, NoSpaceAroundBar(tt.input))
		})
	}
}

func TestNoSpaceBeforeCloseBracket(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "no brackets", input: "Title", want: "Title"},
		{name: "square bracket", input: "[Tag ]", want: "[Tag]"},
		{name: "round bracket", input: "(Info )", want: "(Info)"},
		{name: "nested closing brackets", input: "[A (B) ]", want: "[A (B)]"},
		{name: "single space only", input: "[Tag  ]", want: "[Tag ]"},
		{name: "multiple occurrences", input: "[A ] (B ) [C (D ) ]", want: "[A] (B) [C (D)]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, NoSpaceBeforeCloseBracket(tt.input))
		})
	}
}

func TestNoSpaceAfterOpenBracket(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "no brackets", input: "Title", want: "Title"},
		{name: "square bracket", input: "[ Tag]", want: "[Tag]"},
		{name: "round bracket", input: "( Info)", want: "(Info)"},
		{name: "single space only", input: "[  Tag]", want: "[ Tag]"},
		{name: "multiple occurrences", input: "[ A] ( B) [ ( C)]", want: "[A] (B) [(C)]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, NoSpaceAfterOpenBracket(tt.input))
		})
	}
}

func TestNormalizeBrackets(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "ASCII brackets unchanged", input: "[Tag] (Info)", want: "[Tag] (Info)"},
		{name: "lenticular brackets", input: "【Author】Title", want: "[Author]Title"},
		{name: "fullwidth square brackets", input: "［Group］Title", want: "[Group]Title"},
		{name: "fullwidth parentheses", input: "（Info）Title", want: "(Info)Title"},
		{name: "mixed brackets", input: "【A】［B］（C）[D](E)", want: "[A][B](C)[D](E)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, NormalizeBrackets(tt.input))
		})
	}
}

func TestNormalizeWaveDash(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "ASCII tilde unchanged", input: "Title ~Subtitle~", want: "Title ~Subtitle~"},
		{name: "no wave dash unchanged", input: "Title", want: "Title"},
		{name: "wave dash", input: "Title〜Subtitle", want: "Title~Subtitle"},
		{name: "fullwidth tilde", input: "Title～Subtitle", want: "Title~Subtitle"},
		{name: "mixed wave dashes", input: "A〜B～C~D", want: "A~B~C~D"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, NormalizeWaveDash(tt.input))
		})
	}
}
