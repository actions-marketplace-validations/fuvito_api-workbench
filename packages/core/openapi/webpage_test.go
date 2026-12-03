package openapi

import (
	"errors"
	"strings"
	"testing"
)

// CS-SPEC-004: the address of a page about a spec, not of the spec, is said to be that.
func TestAWebPageIsSaidToBeOne(t *testing.T) {
	// as GitHub answers a "blob" address: its styling would give a YAML error on some line
	page := "\n\n<!DOCTYPE html>\n<html lang=\"en\">\n<head><style>\n  :root { --tab-size-preference: 4; }\n</style></head><body>openapi: 3.0.0</body></html>\n"
	for name, data := range map[string]string{
		"a page": page, "with a byte order mark": "\xef\xbb\xbf" + page, "no doctype": "  <HTML><body/></HTML>",
		"after comments": "<!-- a -->\n<!-- b -->\n<!doctype HTML><html></html>",
	} {
		for _, format := range []string{"json", "yaml"} {
			_, err := ParseBytes([]byte(data), format)
			if !errors.Is(err, ErrWebPage) || !strings.Contains(err.Error(), "Raw button") || strings.Contains(err.Error(), "line ") {
				t.Errorf("%s as %s: %v", name, format, err)
			}
		}
	}
	for name, data := range map[string]string{
		"a spec":                  "openapi: 3.0.0\ninfo: {title: '<html>', version: '1'}\npaths: {}\n",
		"a spec after a comment":  "# <!doctype html>\nopenapi: 3.0.0\ninfo: {title: t, version: '1'}\npaths: {}\n",
		"other markup":            "<?xml version=\"1.0\"?><a/>",
		"an unfinished comment":   "<!-- <html>",
		"empty":                   "",
		"json that mentions html": "{\"openapi\":\"3.0.0\",\"info\":{\"title\":\"<html>\",\"version\":\"1\"},\"paths\":{}}",
	} {
		if IsWebPage([]byte(data)) {
			t.Errorf("%s is not a web page", name)
		}
	}
}

func TestRawFileAddress(t *testing.T) {
	for page, want := range map[string]string{
		"https://github.com/go-api-libs/freepublicapis/blob/main/api/openapi.json": "https://raw.githubusercontent.com/go-api-libs/freepublicapis/main/api/openapi.json",
		"https://www.github.com/o/r/blob/v1.2/openapi.yaml?plain=1#L3":             "https://raw.githubusercontent.com/o/r/v1.2/openapi.yaml",
		"https://github.com/o/r/blob/main/with%20space/openapi.yaml":               "https://raw.githubusercontent.com/o/r/main/with%20space/openapi.yaml",
		"https://github.com/o/r/tree/main/api":                                     "",
		"https://github.com/o/r":                                                   "",
		"https://raw.githubusercontent.com/o/r/main/openapi.yaml":                  "",
		"https://github.com.evil.test/o/r/blob/main/openapi.yaml":                  "",
		"https://example.com/o/r/blob/main/openapi.yaml":                           "",
		"/downloads/openapi.yaml":                                                  "",
	} {
		if got := RawFileAddress(page); got != want {
			t.Errorf("%s: %q, want %q", page, got, want)
		}
	}
}
