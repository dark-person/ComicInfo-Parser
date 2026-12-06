package dateprov

// dateFormat represents which format parsed date used.
type dateFormat int

const (
	formatNone         dateFormat = iota // dateFormat that No date parsed (0).
	formatYear                           // dateFormat that is "yyyy" (1).
	formatYearMonth                      // dateFormat that is "yyyyMM" (2).
	formatYearMonthDay                   // dateFormat that is "yyyyMMdd" (3).
)
