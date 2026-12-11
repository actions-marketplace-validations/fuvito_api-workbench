package main

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/executor"
)

func TestErrorKindOfARequest(t *testing.T) {
	for want, err := range map[string]error{
		errorNotSent:   fmt.Errorf("wrapped: %w", &executor.NotSentError{Err: errors.New("bad address")}),
		errorCancelled: fmt.Errorf("executing request: %w", context.Canceled),
		"":             errors.New("executing request: connection refused"),
	} {
		if got := errorKind(err); got != want {
			t.Errorf("%v: kind %q, want %q", err, got, want)
		}
	}
}

func TestExecuteMarksARequestThatWasNotSent(t *testing.T) {
	svc := NewRequestService(nil, nil)
	svc.setContext(context.Background())
	svc.close()
	svc.store = nil
	for name, url := range map[string]string{"a value nothing defines": "http://localhost/{{id}}", "a bad address": "ftp://x/a"} {
		if got := svc.Execute(RequestInput{Method: "GET", URL: url}); got.ErrorKind != errorNotSent {
			t.Errorf("%s: kind %q, error %q", name, got.ErrorKind, got.Error)
		}
	}
}
