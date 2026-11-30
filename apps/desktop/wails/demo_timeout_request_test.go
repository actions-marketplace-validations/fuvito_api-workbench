package main

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The demo's two waiting requests: one is answered after a wait, one gives up first.
func TestDemoWaitingRequestsSucceedAndTimeOut(t *testing.T) {
	isolateHome(t)
	resetDemoState()
	srv := httptest.NewServer(newDemoMux())
	defer srv.Close()
	ws := newWS(t, t.TempDir())
	svc := NewRequestService(nil, nil)
	svc.setContext(context.Background())
	svc.close()
	svc.store = nil

	send := func(file string) (ResponseOutput, time.Duration) {
		t.Helper()
		data, err := demoWorkspaceFS.ReadFile("demo_workspace/requests/6-misc/" + file)
		if err != nil {
			t.Fatal(err)
		}
		path := writeDemoRequest(t, ws.GetWorkspacePath(), file, data)
		loaded, err := ws.LoadRequest(path)
		if err != nil {
			t.Fatal(err)
		}
		in := RequestInput{Method: loaded.Method, URL: strings.ReplaceAll(loaded.URL, "{{baseUrl}}", srv.URL), QueryParams: loaded.QueryParams, TimeoutMs: loaded.TimeoutMs}
		start := time.Now()
		return svc.Execute(in), time.Since(start)
	}

	if got, took := send("slow-request.yaml"); got.StatusCode != 200 || got.Error != "" || took < 1900*time.Millisecond {
		t.Errorf("slow request: status %d, error %q, after %v", got.StatusCode, got.Error, took)
	}
	got, took := send("timeout-request.yaml")
	if got.Error == "" || got.ErrorKind != "" || got.Explanation == nil || got.Explanation.Kind != "timeout" {
		t.Errorf("timeout request: kind %q, error %q, explanation %+v", got.ErrorKind, got.Error, got.Explanation)
	}
	if took < 2900*time.Millisecond || took > 4900*time.Millisecond {
		t.Errorf("it should give up after about 3s, before the 5s answer; took %v", took)
	}
}

// writeDemoRequest puts an embedded demo request into the test workspace.
func writeDemoRequest(t *testing.T, dir, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
