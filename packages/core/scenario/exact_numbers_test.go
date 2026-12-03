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
	"github.com/fuvito/api-workbench/packages/core/serialization"
)

// Above 2^53 a float64 cannot tell neighbouring whole numbers apart (CS-RUN-051): read that way,
// a JSON scenario passed on the neighbour of the expected id and failed on the id itself.
func TestWholeNumbersAbove2To53InJSONScenarios(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":9007199254740993,"ids":[9007199254740993],"huge":18446744073709551615}`))
	}))
	defer srv.Close()

	file := `{"schemaVersion":"1","title":"t","steps":[{"label":"a","request":{"schemaVersion":"1","method":"GET","url":"` + srv.URL + `"},"assertions":[
		{"type":"jsonpath","path":"$.id","operator":"eq","expected":9007199254740993},
		{"type":"jsonpath","path":"$.ids","operator":"eq","expected":[9007199254740993]},
		{"type":"jsonpath","path":"$.huge","operator":"eq","expected":18446744073709551615},
		{"type":"jsonpath","path":"$.id","operator":"eq","expected":9007199254740992}]}]}`
	sc, err := serialization.ParseScenarioFile([]byte(file), "s.json")
	if err != nil {
		t.Fatal(err)
	}
	result := scenario.New(executor.New(executor.Options{})).Run(context.Background(), sc, &domain.Environment{})
	got := result.Steps[0].Assertions
	if len(got) != 4 || !got[0].Passed || !got[1].Passed || !got[2].Passed {
		t.Errorf("the numbers the server sent must pass: %+v", got)
	}
	if got[3].Passed {
		t.Error("eq passed for the neighbouring number")
	}
	for _, format := range []string{"json", "yaml"} {
		out, err := serialization.WriteScenario(sc, format)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"9007199254740993", "18446744073709551615"} {
			if !strings.Contains(string(out), want) {
				t.Errorf("%s is lost on writing %s:\n%s", want, format, out)
			}
		}
	}
}
