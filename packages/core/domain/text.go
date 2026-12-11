package domain

import (
	"fmt"
	"strconv"
)

// ScalarText is a single value from a document (a spec, a scenario, a JSON response) as text. A number
// is written in full: JSON and some YAML numbers are read as floating point, which Go prints as 1e+06
// from a million up, and that is not what was written and not what a server expects.
func ScalarText(v any) string {
	if f, ok := v.(float64); ok {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return fmt.Sprintf("%v", v)
}
