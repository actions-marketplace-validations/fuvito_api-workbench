package executor

import (
	"encoding/base64"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/redact"
)

// Explanation kinds for a response that did arrive.
const (
	ExplainRetryAfter   = "retry-after"
	ExplainUnauthorized = "unauthorized"
)

// maxQuoted is how much of one value from a server an explanation repeats.
const maxQuoted = 200

// ExplainResponse explains the two answers whose headers say something more than the status: a 401,
// and a 429 or 503 with a Retry-After that can be read. For anything else it returns nil.
//
// req is the request that was sent, with its values filled in. It is used only to keep a credential
// the server repeats out of the text. Nothing from the request is quoted.
func ExplainResponse(req *domain.Request, resp *domain.Response) *Explanation {
	if resp == nil {
		return nil
	}
	var e *Explanation
	switch resp.StatusCode {
	case http.StatusUnauthorized:
		e = explainUnauthorized(req, resp)
	case http.StatusTooManyRequests, http.StatusServiceUnavailable:
		e = explainRetryAfter(resp)
	}
	if e != nil {
		e.ID = explanationIDs[e.Kind]
	}
	return e
}

func headerValues(resp *domain.Response, name string) []string {
	var out []string
	for _, h := range resp.Headers {
		if strings.EqualFold(h.Name, name) {
			out = append(out, h.Value)
		}
	}
	return out
}

// explainRetryAfter speaks only for the two forms the header may have: seconds, or an HTTP date.
// The value is read and written again, never quoted.
func explainRetryAfter(resp *domain.Response) *Explanation {
	values := headerValues(resp, "Retry-After")
	if len(values) != 1 {
		return nil
	}
	value := strings.TrimSpace(values[0])
	var wait string
	if seconds, err := strconv.ParseUint(value, 10, 32); err == nil {
		unit := " seconds"
		if seconds == 1 {
			unit = " second"
		}
		wait = "to wait " + strconv.FormatUint(seconds, 10) + unit + " before trying again"
	} else if at, err := http.ParseTime(value); err == nil {
		wait = "not to try again before " + at.UTC().Format(time.RFC1123)
	} else {
		return nil
	}
	return &Explanation{Kind: ExplainRetryAfter,
		What: "The server answered " + strconv.Itoa(resp.StatusCode) + ", and its Retry-After header asks " + wait + ".",
		Check: []string{
			"Wait at least that long before sending it again. That may still not be enough. A scenario step’s retry settings do not read this header.",
			"For a limit on requests, check the API’s rate limits; for a service that is unavailable, check its status or maintenance notices.",
		}}
}

func explainUnauthorized(req *domain.Request, resp *domain.Response) *Explanation {
	what := "The server answered 401: it did not accept the request as authenticated. The status alone does not say why."
	switch {
	case resp.AuthorizationSent:
		what += " The request that got this answer had an Authorization header."
	default:
		what += " The request that got this answer had no Authorization header. That is not necessarily the cause: an API may expect a key or a cookie instead, and a proxy may add credentials."
	}
	if resp.Redirected {
		what += " It was reached through a redirect, and the header is not carried over to another host."
	}
	if challenge := challengeText(req, resp); challenge != "" {
		what += " " + challenge
	}
	return &Explanation{Kind: ExplainUnauthorized, What: what,
		Check: []string{
			"Check how this API expects credentials (its documentation, or the security section of its spec).",
			"If you send credentials, check that they are current and meant for this API and environment, and that the variables they come from have the values you expect.",
			"If the request looks right, look for it in the server’s logs.",
		}}
}

var (
	challengeScheme = regexp.MustCompile(`^\s*([A-Za-z][A-Za-z0-9_-]{0,19})(?:\s|,|$)`)
	challengeParam  = regexp.MustCompile(`(?i)(?:^|[\s,])(error|error_description|scope)\s*=\s*(?:"((?:[^"\\]|\\.)*)"|([^\s,"]+))`)
)

// challengeText repeats the scheme and the three parameters of RFC 6750 from the first
// WWW-Authenticate header, and nothing else of it: it comes from the server.
func challengeText(req *domain.Request, resp *domain.Response) string {
	values := headerValues(resp, "WWW-Authenticate")
	if len(values) == 0 {
		return ""
	}
	m := challengeScheme.FindStringSubmatch(values[0])
	if m == nil {
		return ""
	}
	text := "Its WWW-Authenticate header names the scheme " + safeQuote(req, m[1])
	var params []string
	seen := map[string]bool{}
	for _, p := range challengeParam.FindAllStringSubmatch(values[0], -1) {
		name, value := strings.ToLower(p[1]), p[2]+p[3]
		if seen[name] || value == "" {
			continue
		}
		seen[name] = true
		params = append(params, name+" “"+safeQuote(req, value)+"”")
	}
	if len(params) > 0 {
		text += ", with " + strings.Join(params, ", ")
	}
	return text + "."
}

// safeQuote removes the request's own credentials and anything that looks like a token from a value
// before it is repeated, then limits its length.
func safeQuote(req *domain.Request, value string) string {
	for _, secret := range sentCredentials(req) {
		value = strings.ReplaceAll(value, secret, "[redacted]")
	}
	value = redact.Tokens(strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return ' '
	}, value))
	if runes := []rune(value); len(runes) > maxQuoted {
		value = string(runes[:maxQuoted]) + "…"
	}
	return value
}

// sentCredentials lists what in a request a server could repeat that must not be shown again.
func sentCredentials(req *domain.Request) []string {
	if req == nil {
		return nil
	}
	var out []string
	add := func(values ...string) {
		for _, v := range values {
			// shorter than this, replacing would eat ordinary words
			if len(v) >= 4 {
				out = append(out, v)
			}
		}
	}
	for _, h := range req.Headers {
		if strings.EqualFold(h.Name, "Authorization") || strings.EqualFold(h.Name, "Cookie") || redact.IsSensitiveName(h.Name) {
			// the whole value first, then its parts: "Bearer abc", "a=1; b=2"
			add(h.Value)
			for _, part := range strings.FieldsFunc(h.Value, func(r rune) bool { return r == ' ' || r == ';' }) {
				if _, v, found := strings.Cut(part, "="); found {
					add(v)
				}
				if !strings.EqualFold(part, "bearer") && !strings.EqualFold(part, "basic") {
					add(part)
				}
			}
		}
	}
	for _, q := range req.QueryParams {
		if redact.IsSensitiveName(q.Name) {
			add(q.Value)
		}
	}
	if a := req.Auth; a != nil {
		if a.Bearer != nil {
			add(a.Bearer.Token)
		}
		if a.Basic != nil {
			add(base64.StdEncoding.EncodeToString([]byte(a.Basic.Username+":"+a.Basic.Password)), a.Basic.Password)
		}
		if a.APIKey != nil {
			add(a.APIKey.Value)
		}
	}
	return out
}
