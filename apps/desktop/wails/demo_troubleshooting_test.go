package main

import (
	"context"
	"net"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

// The demo's troubleshooting folder is there to show each explanation, so each step must show the
// one its name promises.
func TestDemoTroubleshootingScenariosShowEachExplanation(t *testing.T) {
	ss, ws := newSS(t)
	resetDemoState()
	srv := httptest.NewServer(newDemoMux())
	defer srv.Close()
	address, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	_, port, err := net.SplitHostPort(address.Host)
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{
		"1-no-response.yaml":       "CS-NET-001 CS-NET-002 CS-NET-003 CS-NET-004",
		"2-answer-with-clues.yaml": "CS-HINT-002 CS-HINT-002 CS-HINT-003 CS-HINT-003",
		"3-missing-value.yaml":     "- CS-HINT-001 - CS-HINT-001 CS-NET-002 CS-HINT-001",
		"4-expected-errors.yaml":   "- -",
	} {
		data, err := demoWorkspaceFS.ReadFile("demo_workspace/scenarios/5-troubleshooting/" + file)
		if err != nil {
			t.Fatal(err)
		}
		text := strings.ReplaceAll(strings.ReplaceAll(string(data), "{{baseUrl}}", "http://localhost:"+port), "DEMO_PORT", port)
		path := writeFile(t, filepath.Join(ws.workspacePath, "scenarios", file), text)
		result := ss.RunScenario(path, "", 0)
		var got []string
		for _, step := range result.Steps {
			id := "-"
			if step.Explanation != nil {
				id = step.Explanation.ID
			}
			got = append(got, id)
		}
		if strings.Join(got, " ") != want || result.Error != "" {
			t.Errorf("%s: %q, want %q (%s) %+v", file, strings.Join(got, " "), want, result.Error, result.Steps)
		}
	}
}

func TestDemoTroubleshootingRequestsShowEachExplanation(t *testing.T) {
	isolateHome(t)
	resetDemoState()
	srv := httptest.NewServer(newDemoMux())
	defer srv.Close()
	port := srv.URL[strings.LastIndex(srv.URL, ":")+1:]
	ws := newWS(t, t.TempDir())
	svc := NewRequestService(nil, nil)
	svc.setContext(context.Background())
	svc.close()
	svc.store = nil
	for file, want := range map[string]string{
		"rate-limited.yaml": "CS-HINT-002", "unavailable.yaml": "CS-HINT-002",
		"not-authenticated.yaml": "CS-HINT-003", "wrong-token.yaml": "CS-HINT-003",
		"name-not-found.yaml": "CS-NET-001", "connection-refused.yaml": "CS-NET-002", "tls-failed.yaml": "CS-NET-003",
	} {
		data, err := demoWorkspaceFS.ReadFile("demo_workspace/requests/9-troubleshooting/" + file)
		if err != nil {
			t.Fatal(err)
		}
		loaded, err := ws.LoadRequest(writeDemoRequest(t, ws.GetWorkspacePath(), file, data))
		if err != nil {
			t.Fatal(err)
		}
		url := strings.ReplaceAll(strings.ReplaceAll(loaded.URL, "{{baseUrl}}", srv.URL), "DEMO_PORT", port)
		out := svc.Execute(RequestInput{Method: loaded.Method, URL: url, Auth: loaded.Auth})
		if out.Explanation == nil || out.Explanation.ID != want {
			t.Errorf("%s: want %s, got %+v (status %d, %s)", file, want, out.Explanation, out.StatusCode, out.Error)
		}
		// the wrong token must really be sent, or it shows the same as no token
		if file == "wrong-token.yaml" && (out.Explanation == nil || !strings.Contains(out.Explanation.What, "had an Authorization header")) {
			t.Errorf("%s did not send its token: %+v", file, out.Explanation)
		}
	}
}
