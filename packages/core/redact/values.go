package redact

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// HideValues replaces every occurrence of each secret in s with mask, except inside one of the
// names: a short secret that is part of a variable name would otherwise turn shopToken into
// ***Token and hide what a message is about. A name is public, it is written in the files; only a
// name that is longer than the secret and stands as a whole word is left, so the secret itself,
// and any other text that holds it, is still masked.
func HideValues(s string, secrets, names []string, mask string) string {
	secrets = slices.Clone(secrets)
	// longest first, so a secret that contains another is replaced whole
	slices.SortStableFunc(secrets, func(a, b string) int { return len(b) - len(a) })
	for _, secret := range secrets {
		if secret == "" || !strings.Contains(s, secret) {
			continue
		}
		kept := wordsToKeep(s, secret, names)
		var b strings.Builder
		for from := 0; ; {
			i := strings.Index(s[from:], secret)
			if i < 0 {
				b.WriteString(s[from:])
				break
			}
			at, end := from+i, from+i+len(secret)
			if slices.ContainsFunc(kept, func(w [2]int) bool { return w[0] <= at && end <= w[1] }) {
				b.WriteString(s[from:end])
			} else {
				b.WriteString(s[from:at])
				b.WriteString(mask)
			}
			from = end
		}
		s = b.String()
	}
	return s
}

// wordsToKeep are the places in s where a name holding secret stands as a whole word.
func wordsToKeep(s, secret string, names []string) [][2]int {
	var out [][2]int
	for _, name := range names {
		if len(name) <= len(secret) || !strings.Contains(name, secret) {
			continue
		}
		for from := 0; ; {
			i := strings.Index(s[from:], name)
			if i < 0 {
				break
			}
			at, end := from+i, from+i+len(name)
			before, _ := utf8.DecodeLastRuneInString(s[:at])
			after, _ := utf8.DecodeRuneInString(s[end:])
			if (at == 0 || !inName(before)) && (end == len(s) || !inName(after)) {
				out = append(out, [2]int{at, end})
			}
			from = at + 1
		}
	}
	return out
}

func inName(r rune) bool { return r == '_' || r == '-' || unicode.IsLetter(r) || unicode.IsDigit(r) }
