package formatter

import "strings"

// Trim will remove all leading/trailing space.
// This rule is act as safety measure to cleanup, and SHOULD place in last rule in formatter.
func Trim(input string) string {
	return strings.TrimSpace(input)
}

// NoDuplicateSpaceAndTrim collapses runs of whitespace into a single ASCII space
// and removes leading and trailing whitespace.
func NoDuplicateSpaceAndTrim(input string) string {
	return strings.Join(strings.Fields(input), " ")
}

// NoEmptyBrackets will remove all bracket that has actually no content inside.
func NoEmptyBrackets(input string) string {
	t := input

	t = strings.ReplaceAll(t, "[]", "")
	t = strings.ReplaceAll(t, "()", "")
	t = strings.ReplaceAll(t, "[ ]", "")
	t = strings.ReplaceAll(t, "( )", "")

	return t
}

// SpaceBeforeOpenBracket inserts a space before every '[' and '(' character.
func SpaceBeforeOpenBracket(input string) string {
	t := strings.ReplaceAll(input, "[", " [")
	t = strings.ReplaceAll(t, "(", " (")
	return t
}

// SpaceAfterCloseBracket inserts a space after every ']' and ')' character.
func SpaceAfterCloseBracket(input string) string {
	t := strings.ReplaceAll(input, "]", "] ")
	t = strings.ReplaceAll(t, ")", ") ")
	return t
}

// JoinClosingBrackets removes the space between ')' and ']' (replacing ") ]" with ")]").
func JoinClosingBrackets(input string) string {
	t := strings.ReplaceAll(input, ") ]", ")]")
	return t
}

// NoSpaceAroundBar removes the space around fullwidth vertical bar '｜'.
func NoSpaceAroundBar(input string) string {
	t := input

	t = strings.ReplaceAll(t, " ｜", "｜")
	t = strings.ReplaceAll(t, "｜ ", "｜")
	return t
}

// NoSpaceBeforeCloseBracket removes a single ASCII space immediately before ']' and ')'.
func NoSpaceBeforeCloseBracket(input string) string {
	t := strings.ReplaceAll(input, " ]", "]")
	t = strings.ReplaceAll(t, " )", ")")
	return t
}

// NoSpaceAfterOpenBracket removes a single ASCII space immediately after '[' and '('.
func NoSpaceAfterOpenBracket(input string) string {
	t := strings.ReplaceAll(input, "[ ", "[")
	t = strings.ReplaceAll(t, "( ", "(")
	return t
}

// NormalizeBrackets replaces CJK and fullwidth square brackets with ASCII square brackets '[' and ']'.
func NormalizeBrackets(input string) string {
	t := input

	t = strings.ReplaceAll(t, "【", "[")
	t = strings.ReplaceAll(t, "】", "]")
	t = strings.ReplaceAll(t, "［", "[")
	t = strings.ReplaceAll(t, "］", "]")
	t = strings.ReplaceAll(t, "（", "(")
	t = strings.ReplaceAll(t, "）", ")")
	return t
}

// NormalizeBrackets replaces CJK wave dash and fullwidth tilde with ASCII tilde '~'.
func NormalizeWaveDash(input string) string {
	t := input

	t = strings.ReplaceAll(t, "〜", "~")
	t = strings.ReplaceAll(t, "～", "~")

	return t
}
