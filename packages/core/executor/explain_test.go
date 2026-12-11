package executor_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/executor"
)

func failing(t *testing.T, ctx context.Context, url string, timeout time.Duration) error {
	t.Helper()
	_, err := executor.New(executor.Options{}).Execute(ctx, &domain.Request{Method: domain.MethodPOST, URL: url, Timeout: timeout})
	if err == nil {
		t.Fatalf("%s: expected an error", url)
	}
	return err
}

// The errors come from real connections, so that a change in how Go or the system words or types
// them is noticed.
func TestExplainRealNetworkErrors(t *testing.T) {
	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closed.Close()
	plain := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer plain.Close()
	untrusted := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer untrusted.Close()

	release := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/body" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("start"))
			w.(http.Flusher).Flush()
		}
		<-release
	}))
	defer slow.Close()
	defer close(release)

	for name, c := range map[string]struct {
		url     string
		timeout time.Duration
		kind    string
		says    string
	}{
		"unknown name":           {"http://no-such-host.invalid/a", 20 * time.Second, executor.ExplainNameNotFound, "could not be looked up"},
		"nobody listening":       {closed.URL, 20 * time.Second, executor.ExplainRefused, "Nothing accepted the connection"},
		"untrusted certificate":  {untrusted.URL, 20 * time.Second, executor.ExplainTLS, "certificate was not accepted"},
		"https to a http server": {"https" + strings.TrimPrefix(plain.URL, "http"), 20 * time.Second, executor.ExplainTLS, "did not answer with TLS"},
		"no answer in time":      {slow.URL, 150 * time.Millisecond, executor.ExplainTimeout, "may still have received the request"},
		"answer not finished":    {slow.URL + "/body", 150 * time.Millisecond, executor.ExplainTimeout, "started to answer"},
	} {
		err := failing(t, context.Background(), c.url, c.timeout)
		got := executor.Explain(err)
		if got == nil || got.Kind != c.kind || !strings.Contains(got.What, c.says) || len(got.Check) == 0 {
			t.Errorf("%s: error %v\n got %+v", name, err, got)
		}
	}
}

func TestExplainTimeoutNeverClaimsTheServerDidNothing(t *testing.T) {
	for _, err := range []error{
		context.DeadlineExceeded,
		errors.Join(errors.New("reading response body"), context.DeadlineExceeded),
	} {
		got := executor.Explain(err)
		if got == nil || !strings.Contains(got.What, "Do not assume nothing happened") {
			t.Errorf("%v: %+v", err, got)
		}
	}
	// a connection that was never made is the one timeout that does not need the warning
	dial := &net.OpError{Op: "dial", Err: context.DeadlineExceeded}
	if got := executor.Explain(dial); got == nil || !strings.Contains(got.What, "connection was not made") {
		t.Errorf("dial: %+v", got)
	}
}

func TestExplainSaysNothingItDoesNotKnow(t *testing.T) {
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	for name, err := range map[string]error{
		"no error":  nil,
		"cancelled": failing(t, cancelled, "http://localhost:1", time.Second),
		"not sent":  failing(t, context.Background(), "ftp://x.invalid", time.Second),
		"other":     errors.New("executing request: stopped after 10 redirects"),
	} {
		if got := executor.Explain(err); got != nil {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestExplainIgnoresWordsInTheAddress(t *testing.T) {
	dropped := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err == nil {
			_ = conn.Close()
		}
	}))
	defer dropped.Close()
	for _, path := range []string{"/tls:/x509:/a", "/connection%20refused", "/timeout"} {
		err := failing(t, context.Background(), dropped.URL+path, 20*time.Second)
		if got := executor.Explain(err); got != nil {
			t.Errorf("%s: a dropped connection has no explanation, got %q for %v", path, got.Kind, err)
		}
	}
}

func TestExplanationQuotesNothingFromTheRequest(t *testing.T) {
	err := failing(t, context.Background(), "http://user:hunter2@no-such-host.invalid/a?token=abc123", 20*time.Second)
	got := executor.Explain(err)
	if got == nil {
		t.Fatalf("no explanation for %v", err)
	}
	text := got.What + strings.Join(got.Check, " ")
	for _, secret := range []string{"hunter2", "abc123", "no-such-host"} {
		if strings.Contains(text, secret) {
			t.Errorf("the explanation quotes %q: %s", secret, text)
		}
	}
}
