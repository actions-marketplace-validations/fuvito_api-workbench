package executor

import (
	"net/http"
	"strings"
)

// NotSentError is an error found before anything went to the network: the request, or the
// executor's own set-up, is at fault, not the connection. Its text is that of the error it wraps.
type NotSentError struct{ Err error }

func (e *NotSentError) Error() string { return e.Err.Error() }
func (e *NotSentError) Unwrap() error { return e.Err }

// refusedByTransport reports whether the HTTP client rejected the request itself. These errors come
// from the same call as network errors, so they are told apart by what is wrong with the request.
func refusedByTransport(req *http.Request, err error) bool {
	scheme := strings.ToLower(req.URL.Scheme)
	return (scheme != "http" && scheme != "https") || req.URL.Host == "" ||
		strings.Contains(err.Error(), "net/http: invalid header field")
}
