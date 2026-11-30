package conformance_test

import (
	"testing"

	"github.com/fuvito/api-workbench/packages/core/conformance"
)

// The messages are as Go writes them: the method and address, then the cause.
func TestNetworkErrorKindIgnoresTheAddress(t *testing.T) {
	for msg, want := range map[string]string{
		`executing request: Get "http://h/conform-fail/timeout/connection-reset": EOF`:                      conformance.NetBrokenBody,
		`executing request: Get "http://h/certificates": EOF`:                                               conformance.NetBrokenBody,
		`executing request: Post "http://tls:80/x509/a?q=\"timed out\"": EOF`:                               conformance.NetBrokenBody,
		`executing request: Get "http://h/connection refused/redirect": EOF`:                                conformance.NetBrokenBody,
		`executing request: Get "/timeout/loop": stopped after 10 redirects`:                                conformance.NetRedirectLoop,
		`executing request: Get "http://h/a": context deadline exceeded`:                                    conformance.NetTimeout,
		`executing request: Get "http://timeout.invalid/a": dial tcp: lookup timeout.invalid: no such host`: conformance.NetUnreachable,
		`executing request: Get "https://h/timeout": tls: failed to verify certificate: x509: unknown`:      conformance.NetTLS,
		`executing request: Get "http://h/eof": dial tcp 127.0.0.1:1: connect: connection refused`:          conformance.NetUnreachable,
		`reading response body: unexpected EOF`:                                                             conformance.NetBrokenBody,
	} {
		if got := conformance.NetworkErrorKind(msg); got != want {
			t.Errorf("%s: kind %q, want %q", msg, got, want)
		}
	}
}
