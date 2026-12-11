package executor

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/url"
	"strings"
)

// Explanation kinds.
const (
	ExplainNameNotFound = "name-not-found"
	ExplainRefused      = "connection-refused"
	ExplainTLS          = "tls"
	ExplainTimeout      = "timeout"
)

// Explanation says in plain language why a request failed and what to look at. The raw error or the
// response is always shown beside it.
//
// The text for a request with no response is fixed: it quotes nothing from the request or the error,
// so it cannot carry a secret. See ExplainResponse and the scenario package for the others.
//
// A redirect makes earlier requests of the same call reach a server before a later one fails, so no
// explanation claims that nothing happened on the server.
type Explanation struct {
	// ID names the explanation in the catalog of what is checked, for example CS-NET-002.
	ID    string   `json:"id"`
	Kind  string   `json:"kind"`
	What  string   `json:"what"`
	Check []string `json:"check"`
}

// ExplainMissingValue is a step that was not sent because an earlier step did not supply a value.
// The scenario package builds it, because only it knows the steps.
const (
	ExplainMissingValue = "missing-value"
	IDMissingValue      = "CS-HINT-001"
)

// explanationIDs gives each kind its catalog ID. An ID is never reused.
var explanationIDs = map[string]string{
	ExplainNameNotFound: "CS-NET-001",
	ExplainRefused:      "CS-NET-002",
	ExplainTLS:          "CS-NET-003",
	ExplainTimeout:      "CS-NET-004",
	ExplainRetryAfter:   "CS-HINT-002",
	ExplainUnauthorized: "CS-HINT-003",
}

// Line is the explanation as one line, for reports that have no room for a list.
func (e *Explanation) Line() string {
	return e.What + " Check: " + strings.Join(e.Check, " ") + " [" + e.ID + "]"
}

// Explain returns the explanation of an error from Execute, or nil for an error it does not know.
// A request that was not sent has its reason in the error itself, and a cancelled one needs none.
func Explain(err error) *Explanation {
	e := explain(err)
	if e != nil {
		e.ID = explanationIDs[e.Kind]
	}
	return e
}

func explain(err error) *Explanation {
	var notSent *NotSentError
	if err == nil || errors.As(err, &notSent) || errors.Is(err, context.Canceled) {
		return nil
	}
	// Words are looked for in the cause, not in the address that url.Error puts in front of it.
	text := strings.ToLower(err.Error())
	var requestErr *url.Error
	if errors.As(err, &requestErr) {
		text = strings.ToLower(requestErr.Err.Error())
	}

	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		return explainTimeout(err, text)
	}

	var dns *net.DNSError
	if errors.As(err, &dns) {
		return &Explanation{Kind: ExplainNameNotFound, What: "The server name in the address could not be looked up, so no HTTP response arrived.",
			Check: []string{
				"Check the spelling of the host name in the address, and the variables it is built from.",
				"Check that this computer can look the name up (DNS, VPN, or a name that only exists inside another network).",
			}}
	}

	var verify *tls.CertificateVerificationError
	var unknown x509.UnknownAuthorityError
	var host x509.HostnameError
	var invalid x509.CertificateInvalidError
	var header tls.RecordHeaderError
	switch {
	case strings.Contains(text, "server gave http response to https client"), errors.As(err, &header):
		return &Explanation{Kind: ExplainTLS, What: "A secure (TLS) connection could not be set up: the other side did not answer with TLS. No HTTP response arrived over it.",
			Check: []string{
				"Check whether the server expects http:// instead of https://.",
				"Check the port: it may be the plain HTTP port.",
			}}
	case errors.As(err, &verify), errors.As(err, &unknown), errors.As(err, &host), errors.As(err, &invalid),
		strings.Contains(text, "x509:"), strings.Contains(text, "tls:"):
		return &Explanation{Kind: ExplainTLS, What: "A secure (TLS) connection could not be set up, because a certificate was not accepted or the two sides could not agree. No HTTP response arrived over it.",
			Check: []string{
				"Read the error below: it says whether the certificate is from an unknown authority, is for another host name, or is out of date.",
				"For a private authority, add its certificate (command line: --ca-cert; app: the CA certificate file in Settings).",
				"If the server asks for a client certificate, set the client certificate and key.",
			}}
	}

	// Windows and Unix word a refused connection differently, and share no error value for it.
	if strings.Contains(text, "connection refused") || strings.Contains(text, "actively refused") {
		return &Explanation{Kind: ExplainRefused, What: "Nothing accepted the connection at that address and port, so no HTTP response arrived.",
			Check: []string{
				"Check that the server is running.",
				"Check the host and port in the address. If a proxy is set, check that it is running too.",
			}}
	}
	return nil
}

func explainTimeout(err error, text string) *Explanation {
	const mayHaveHappened = "The server may still have received the request and acted on it. Do not assume nothing happened: for a request that changes data, check before sending it again."
	longer := "If a slow answer is expected, allow more time (the request's timeout, or the default timeout)."

	var op *net.OpError
	switch {
	case strings.Contains(text, "reading response body"):
		return &Explanation{Kind: ExplainTimeout, What: "The server started to answer, but the response did not finish within the time limit. " + mayHaveHappened,
			Check: []string{"Find out why the response is slow or never ends (a large body, or a stream).", longer}}
	case errors.As(err, &op) && op.Op == "dial":
		return &Explanation{Kind: ExplainTimeout, What: "A connection was not made within the time limit, so no HTTP response arrived.",
			Check: []string{"Check the host and port in the address.", "Check what lies between: a firewall, a VPN or a proxy.", longer}}
	}
	return &Explanation{Kind: ExplainTimeout, What: "No complete response arrived within the time limit. " + mayHaveHappened,
		Check: []string{"Check the server's logs to see whether the request arrived and how long it took.", longer}}
}
