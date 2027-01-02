package formatter

// formatterRule transforms an input string according to a single formatting rule.
type formatterRule func(string) string

// Formatter applies an ordered sequence of formatting rules to strings.
type Formatter struct {
	rules []formatterRule // Rules applied in order during Format.
}

// New returns a Formatter with no rules configured.
func New() *Formatter {
	return &Formatter{rules: make([]formatterRule, 0)}
}

// Default returns a Formatter preconfigured with the standard set of rules
// for normalizing comic file and directory names.
func Default() *Formatter {
	f := New()
	f.AddRules(
		// Normalize special characters
		NormalizeBrackets,
		NormalizeWaveDash,

		// Remove empty brackets
		NoDuplicateSpaceAndTrim,
		NoEmptyBrackets,

		// Ensure spacing around bracket boundaries
		SpaceBeforeOpenBracket,
		SpaceAfterCloseBracket,

		// Clean up spacing, collapse space before strip
		NoDuplicateSpaceAndTrim,
		NoSpaceBeforeCloseBracket,
		NoSpaceAfterOpenBracket,
		NoSpaceAroundBar,

		// Safe Cleanup
		Trim,
	)
	return f
}

// AddRules appends one or more formatting rules to the formatter.
// Rules are executed in the order they are added.
//
// It panics if any provided rule is nil.
func (f *Formatter) AddRules(rule formatterRule, others ...formatterRule) {
	if rule == nil {
		panic("nil rule is passing")
	}
	for _, r := range others {
		if r == nil {
			panic("nil rule is passing")
		}
	}

	f.rules = append(f.rules, rule)
	f.rules = append(f.rules, others...)
}

// Format applies all configured rules sequentially to input and returns the result.
func (f *Formatter) Format(input string) string {
	temp := input
	for _, r := range f.rules {
		temp = r(temp)
	}
	return temp
}
