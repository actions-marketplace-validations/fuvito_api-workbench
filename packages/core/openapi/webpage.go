package openapi

import (
	"bytes"
	"errors"
	"net/url"
	"strings"
)

// ErrWebPage is returned for a document that is a web page. The YAML or JSON error such a page would give
// (a line of its styling) says nothing about what to do.
var ErrWebPage = errors.New("this is a web page (HTML), not an OpenAPI document. Give the address of the file itself, one that shows only the YAML or JSON in a browser (on GitHub, the address behind the file's Raw button); if you saved the file from a browser, save the file rather than the page")

// IsWebPage reports whether data is an HTML page: no YAML or JSON document starts that way.
func IsWebPage(data []byte) bool {
	text := bytes.TrimLeft(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), " \t\r\n")
	for bytes.HasPrefix(text, []byte("<!--")) {
		end := bytes.Index(text, []byte("-->"))
		if end < 0 {
			return false
		}
		text = bytes.TrimLeft(text[end+3:], " \t\r\n")
	}
	start := strings.ToLower(string(text[:min(len(text), 15)]))
	return strings.HasPrefix(start, "<!doctype html") || strings.HasPrefix(start, "<html")
}

// RawFileAddress is the address of the file behind a page that shows it, for the pages that can be told
// from their address (a file on github.com). Otherwise it is empty.
func RawFileAddress(page string) string {
	u, err := url.Parse(page)
	if err != nil || (u.Host != "github.com" && u.Host != "www.github.com") {
		return ""
	}
	// owner / repository / blob / branch / path…
	parts := strings.Split(strings.Trim(u.EscapedPath(), "/"), "/")
	if len(parts) < 5 || parts[2] != "blob" {
		return ""
	}
	return "https://raw.githubusercontent.com/" + strings.Join(append(parts[:2:2], parts[3:]...), "/")
}
