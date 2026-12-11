package serialization

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

// maxExactInt is the largest whole number up to which a float64 holds every one (2^53).
const maxExactInt = 1 << 53

// exactExpected reads the expected values of a JSON scenario again where a float64 would have
// changed a whole number, so that it keeps its digits as it does in a YAML file.
func exactExpected(data []byte, sf *ScenarioFile) error {
	var raw struct {
		Steps []struct {
			Assertions []struct {
				Expected json.RawMessage `json:"expected"`
			} `json:"assertions"`
		} `json:"steps"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	for i := range min(len(raw.Steps), len(sf.Steps)) {
		assertions := sf.Steps[i].Assertions
		for k := range min(len(raw.Steps[i].Assertions), len(assertions)) {
			expected := raw.Steps[i].Assertions[k].Expected
			if len(expected) == 0 {
				continue
			}
			dec := json.NewDecoder(bytes.NewReader(expected))
			dec.UseNumber()
			var v any
			if err := dec.Decode(&v); err != nil {
				return err
			}
			assertions[k].Expected = withExactNumbers(v)
		}
	}
	return nil
}

// withExactNumbers turns the json.Number values into what a plain decode gives, except for a whole
// number above 2^53 that fits 64 bits.
func withExactNumbers(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for key, child := range t {
			t[key] = withExactNumbers(child)
		}
	case []any:
		for i, child := range t {
			t[i] = withExactNumbers(child)
		}
	case json.Number:
		if !strings.ContainsAny(t.String(), ".eE") {
			if n, err := strconv.ParseInt(t.String(), 10, 64); err == nil && math.Abs(float64(n)) >= maxExactInt {
				return n
			}
			if n, err := strconv.ParseUint(t.String(), 10, 64); err == nil && n > math.MaxInt64 {
				return n
			}
		}
		f, _ := t.Float64()
		return f
	}
	return v
}
