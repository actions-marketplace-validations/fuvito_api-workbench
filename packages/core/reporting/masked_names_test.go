package reporting_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/reporting"
	"github.com/fuvito/api-workbench/packages/core/scenario"
)

// A secret that is part of a variable name must not mangle the name, and is still masked wherever
// it stands on its own.
func TestASecretInsideAVariableNameLeavesTheNameReadable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"owner":"shop"}`))
	}))
	defer srv.Close()
	env := &domain.Environment{SchemaVersion: "1", Variables: []domain.EnvironmentVariable{{Name: "shopPassword", Value: "shop", Secret: true}}}
	sc := &domain.Scenario{SchemaVersion: "1", Title: "t", Steps: []domain.ScenarioStep{
		{Label: "sign in", FailPolicy: domain.FailPolicyContinue, Request: &domain.Request{SchemaVersion: "1", Method: "GET", URL: srv.URL},
			Assertions:  []domain.Assertion{{Type: domain.AssertionJSONPath, Path: "$.owner", Operator: domain.OperatorEq, Expected: "nobody"}},
			Extractions: []domain.Extraction{{Name: "shopToken", Source: domain.ExtractJSONPath, Path: "$.access_token"}}},
		{Label: "use it", Request: &domain.Request{SchemaVersion: "1", Method: "GET", URL: srv.URL + "/{{shopToken}}"}},
	}}
	result := scenario.New(executor.New(executor.Options{})).Run(context.Background(), sc, env)
	text := reporting.Text(result)
	js, err := reporting.JSON(result)
	if err != nil {
		t.Fatal(err)
	}
	for name, out := range map[string]string{"text": text, "json": string(js)} {
		if strings.Contains(out, "***Token") || strings.Contains(out, "[redacted]Token") || !strings.Contains(out, "shopToken") {
			t.Errorf("%s:\n%s", name, out)
		}
		if strings.Contains(out, `got "shop"`) || strings.Contains(out, `"actual": "shop"`) {
			t.Errorf("%s shows the secret:\n%s", name, out)
		}
	}
}

// The message about a value nothing provides is where the name matters most, and nothing defines it.
func TestANameNothingDefinesStaysReadableToo(t *testing.T) {
	env := &domain.Environment{SchemaVersion: "1", Variables: []domain.EnvironmentVariable{
		{Name: "password", Value: "shop", Secret: true},
		{Name: "base", Value: "http://127.0.0.1:1/{{ shopTenant }}"},
	}}
	for name, url := range map[string]string{"shopToken": "http://127.0.0.1:1/{{shopToken}}", "shopTenant": "{{base}}/x"} {
		sc := &domain.Scenario{SchemaVersion: "1", Title: "t", Steps: []domain.ScenarioStep{
			{Label: "use it", Request: &domain.Request{SchemaVersion: "1", Method: "GET", URL: url}},
		}}
		out := reporting.Text(scenario.New(executor.New(executor.Options{})).Run(context.Background(), sc, env))
		if !strings.Contains(out, "{{"+name+"}}") && !strings.Contains(out, "{{ "+name+" }}") {
			t.Errorf("%s:\n%s", name, out)
		}
	}
}
