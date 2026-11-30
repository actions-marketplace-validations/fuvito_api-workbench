package scenario_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/scenario"
)

// explainServer answers by path.
func explainServer(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login":
			_, _ = w.Write([]byte(`{"session":"x"}`))
		case "/private":
			w.Header().Set("WWW-Authenticate", `Bearer realm="private realm", error="invalid_token", error_description="expired for planted-secret-value"`)
			w.WriteHeader(http.StatusUnauthorized)
		case "/redirect":
			http.Redirect(w, r, "/private", http.StatusFound)
		case "/busy":
			w.Header().Set("Retry-After", r.URL.Query().Get("after"))
			w.WriteHeader(http.StatusTooManyRequests)
		case "/down":
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func runExplain(t *testing.T, from int, steps ...domain.ScenarioStep) *scenario.Result {
	t.Helper()
	return scenario.New(executor.New(executor.Options{})).RunFrom(context.Background(),
		&domain.Scenario{Title: "s", Steps: steps}, nil, from)
}

func explainStep(label, url string) domain.ScenarioStep {
	return domain.ScenarioStep{Label: label, Request: &domain.Request{Method: domain.MethodGET, URL: url}, FailPolicy: domain.FailPolicyContinue}
}

func status(code int) domain.Assertion {
	return domain.Assertion{Type: domain.AssertionStatus, Operator: domain.OperatorEq, Expected: code}
}

func TestMissingValueNamesTheStepThatShouldHaveSetIt(t *testing.T) {
	base := explainServer(t)
	login := explainStep("log in", base+"/login")
	login.Extractions = []domain.Extraction{{Name: "token", Source: domain.ExtractJSONPath, Path: "$.data.token"}}
	use := explainStep("use it", base+"/login?t={{token}}")

	for name, tc := range map[string]struct {
		from  int
		first domain.ScenarioStep
		want  string
	}{
		"the extraction found nothing": {0, login, "{{token}} was to be extracted by step 1 (log in), which got a 200 response, but the extraction did not find the value."},
		"the run started later":        {1, login, "which was skipped: the run started at a later step."},
		"no response": {0, func() domain.ScenarioStep {
			s := login
			s.Request = &domain.Request{Method: domain.MethodGET, URL: "http://no-such-host.invalid/"}
			return s
		}(), "which got no response."},
	} {
		e := runExplain(t, tc.from, tc.first, use).Steps[1].Explanation
		if e == nil || e.ID != "CS-HINT-001" || !strings.Contains(e.What, tc.want) || len(e.Check) != 1 {
			t.Errorf("%s: %+v", name, e)
		}
	}

	// silent when no earlier step declares the value: the error already says where to set it
	later := explainStep("declares it afterwards", base+"/login")
	later.Extractions = login.Extractions
	r := runExplain(t, 0, explainStep("a", base+"/login"), use, later)
	if r.Steps[1].Explanation != nil || r.Steps[1].Error == "" {
		t.Errorf("no earlier step declares it: %+v", r.Steps[1])
	}
}

func TestResponseExplanationsOnlyOnFailedStepsThatDidNotAskForTheStatus(t *testing.T) {
	base := explainServer(t)
	step := func(path string, assertions ...domain.Assertion) scenario.StepResult {
		s := explainStep("s", base+path)
		s.Assertions = assertions
		return runExplain(t, 0, s).Steps[0]
	}
	if r := step("/private", status(200)); r.Explanation == nil || r.Explanation.ID != "CS-HINT-003" {
		t.Errorf("401 that failed: %+v", r.Explanation)
	}
	if r := step("/busy?after=60", status(200)); r.Explanation == nil || r.Explanation.ID != "CS-HINT-002" || !strings.Contains(r.Explanation.What, "to wait 60 seconds") {
		t.Errorf("429 that failed: %+v", r.Explanation)
	}
	for name, r := range map[string]scenario.StepResult{
		"a 401 the step expects":                    step("/private", status(401)),
		"a failed step whose 401 was expected":      step("/private", status(401), domain.Assertion{Type: domain.AssertionHeader, Name: "X-Absent", Operator: domain.OperatorEq, Expected: "y"}),
		"a 401 with nothing asserted, so it passed": step("/private"),
		"a Retry-After that cannot be read":         step("/busy?after=soon", status(200)),
		"a negative Retry-After":                    step("/busy?after=-5", status(200)),
		"503 without the header":                    step("/down", status(200)),
		"another failure":                           step("/login", status(201)),
	} {
		if r.Explanation != nil {
			t.Errorf("%s: %+v", name, r.Explanation)
		}
	}
	if r := step("/busy?after=Wed%2C+21+Oct+2026+07%3A28%3A00+GMT", status(200)); r.Explanation == nil || !strings.Contains(r.Explanation.What, "not to try again before Wed, 21 Oct 2026 07:28:00 UTC") {
		t.Errorf("a date: %+v", r.Explanation)
	}
}

func TestUnauthorizedSaysWhatWasSentAndRepeatsNoCredential(t *testing.T) {
	base := explainServer(t)
	run := func(req *domain.Request) string {
		req.Method = domain.MethodGET
		r := runExplain(t, 0, domain.ScenarioStep{Label: "s", Request: req, Assertions: []domain.Assertion{status(200)}})
		e := r.Steps[0].Explanation
		if e == nil {
			t.Fatalf("no explanation: %+v", r.Steps[0])
		}
		return e.What + " " + strings.Join(e.Check, " ")
	}
	without := run(&domain.Request{URL: base + "/private"})
	for _, want := range []string{"had no Authorization header", "That is not necessarily the cause", "names the scheme Bearer", "error “invalid_token”", "error_description “expired for"} {
		if !strings.Contains(without, want) {
			t.Errorf("lacks %q: %s", want, without)
		}
	}
	if strings.Contains(without, "private realm") {
		t.Errorf("only the three parameters are repeated: %s", without)
	}
	// the server echoes the credential in each way of sending one
	for name, req := range map[string]*domain.Request{
		"auth settings": {URL: base + "/private", Auth: &domain.Auth{Type: domain.AuthBearer, Bearer: &domain.BearerAuth{Token: "planted-secret-value"}}},
		"a header":      {URL: base + "/private", Headers: []domain.Header{{Name: "Authorization", Value: "Bearer planted-secret-value"}}},
		"a cookie":      {URL: base + "/private", Headers: []domain.Header{{Name: "Cookie", Value: "sid=planted-secret-value; a=1"}}},
		"a key header":  {URL: base + "/private", Headers: []domain.Header{{Name: "X-Api-Key", Value: "planted-secret-value"}}},
	} {
		if text := run(req); strings.Contains(text, "planted-secret-value") {
			t.Errorf("%s: the credential is repeated: %s", name, text)
		}
	}
	if text := run(&domain.Request{URL: base + "/private", Headers: []domain.Header{{Name: "Authorization", Value: "Bearer abcdef-value"}}}); !strings.Contains(text, "had an Authorization header") || strings.Contains(text, "abcdef-value") {
		t.Errorf("sent header: %s", text)
	}
	// a password in the address is sent as an Authorization header too
	if text := run(&domain.Request{URL: strings.Replace(base, "http://", "http://user:pw-in-address@", 1) + "/private"}); !strings.Contains(text, "had an Authorization header") || strings.Contains(text, "pw-in-address") {
		t.Errorf("address with a password: %s", text)
	}
	if text := run(&domain.Request{URL: base + "/redirect"}); !strings.Contains(text, "reached through a redirect") {
		t.Errorf("redirect: %s", text)
	}
}
