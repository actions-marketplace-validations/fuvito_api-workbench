// Package httpmethod holds how HTTP methods are shown. colors.json is the one place their colours
// are defined: the HTML reports read it through this package, and the desktop frontend imports the
// same file.
package httpmethod

import (
	_ "embed"
	"encoding/json"
	"strings"
)

// Color is a method's text colour on a dark and on a light background, as #rrggbb.
type Color struct {
	Dark  string `json:"dark"`
	Light string `json:"light"`
}

// Other is the key of the colour for a method that has none of its own.
const Other = "other"

//go:embed colors.json
var colorsJSON []byte

var colors = func() map[string]Color {
	m := map[string]Color{}
	// The file is compiled in, so it can only be broken by an edit, which the package test reports.
	_ = json.Unmarshal(colorsJSON, &m)
	return m
}()

// ColorOf returns the colour of a method, in any letter case.
func ColorOf(method string) Color {
	if c, ok := colors[strings.ToUpper(method)]; ok {
		return c
	}
	return colors[Other]
}
