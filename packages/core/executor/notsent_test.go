package executor_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/executor"
)

func TestErrorsSayWhetherAnythingWasSent(t *testing.T) {
	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closed.Close()
	get := func(url string, headers ...domain.Header) *domain.Request {
		return &domain.Request{Method: domain.MethodGET, URL: url, Headers: headers}
	}
	missingFile := &domain.Request{Method: domain.MethodPOST, URL: closed.URL,
		Body: &domain.RequestBody{Type: domain.BodyMultipart, Content: `[{"n":"f","t":"file","v":"/no/such/file"}]`}}

	for name, c := range map[string]struct {
		req     *domain.Request
		notSent bool
	}{
		"no address":             {get(""), true},
		"no scheme":              {get("example.invalid/a"), true},
		"a scheme it cannot do":  {get("ftp://example.invalid/a"), true},
		"a space in the address": {get("http://exa mple/a"), true},
		"a bad header name":      {get(closed.URL, domain.Header{Name: "bad header", Value: "x"}), true},
		"a bad header value":     {get(closed.URL, domain.Header{Name: "X-A", Value: "a\nb"}), true},
		"an unknown host":        {get("http://no-such-host.invalid/a"), false},
		"nobody listening":       {get(closed.URL), false},
	} {
		_, err := executor.New(executor.Options{}).Execute(context.Background(), c.req)
		var notSent *executor.NotSentError
		if err == nil || errors.As(err, &notSent) != c.notSent {
			t.Errorf("%s: want notSent=%v, got %v", name, c.notSent, err)
		}
	}

	_, err := executor.New(executor.Options{}).Execute(context.Background(), missingFile)
	var notSent *executor.NotSentError
	if !errors.As(err, &notSent) {
		t.Errorf("a missing upload file: want not sent, got %v", err)
	}
}
