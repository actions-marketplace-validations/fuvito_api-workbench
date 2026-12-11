package variables_test

import (
	"os"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/variables"
)

func unsetEnv() *domain.Environment {
	v := func(name, value string) domain.EnvironmentVariable {
		return domain.EnvironmentVariable{Name: name, Value: value}
	}
	return &domain.Environment{Variables: []domain.EnvironmentVariable{
		v("token", "${CLRSIG_TEST_UNSET}"),
		v("header", "Bearer {{token}}"),
		v("escaped", "$${CLRSIG_TEST_UNSET}"),
		v("given", "${CLRSIG_TEST_SET}"),
		v("empty", "${CLRSIG_TEST_EMPTY}"),
		v("host", "localhost"),
	}}
}

func TestOnlyARequestThatUsesAnUnsetReferenceIsNotSendable(t *testing.T) {
	os.Unsetenv("CLRSIG_TEST_UNSET")
	t.Setenv("CLRSIG_TEST_SET", "value")
	t.Setenv("CLRSIG_TEST_EMPTY", "")
	// the command line resolves the environment once and then builds resolvers from the result
	resolvedOnce, _ := variables.ResolveEnvironment(unsetEnv(), variables.NewEngine(1))
	for how, env := range map[string]*domain.Environment{"as read": unsetEnv(), "resolved once": resolvedOnce} {
		for name, tc := range map[string]struct {
			req     domain.Request
			blocked bool
		}{
			"nothing uses it":               {domain.Request{URL: "http://{{host}}/a"}, false},
			"in a header":                   {domain.Request{URL: "http://h", Headers: []domain.Header{{Name: "A", Value: "{{token}}"}}}, true},
			"through another variable":      {domain.Request{URL: "http://h", Headers: []domain.Header{{Name: "A", Value: "{{header}}"}}}, true},
			"in the address":                {domain.Request{URL: "http://h/{{token}}"}, true},
			"in the query":                  {domain.Request{URL: "http://h", QueryParams: []domain.QueryParam{{Name: "q", Value: "{{token}}"}}}, true},
			"in the body":                   {domain.Request{URL: "http://h", Body: &domain.RequestBody{Content: "{{token}}"}}, true},
			"as a bearer token":             {domain.Request{URL: "http://h", Auth: &domain.Auth{Type: domain.AuthBearer, Bearer: &domain.BearerAuth{Token: "{{token}}"}}}, true},
			"inside a calculation":          {domain.Request{URL: "http://h/{{$calc token}}"}, true},
			"an escaped reference is text":  {domain.Request{URL: "http://h", Body: &domain.RequestBody{Content: "{{escaped}}"}}, false},
			"text written in the request":   {domain.Request{URL: "http://h", Body: &domain.RequestBody{Content: "echo ${CLRSIG_TEST_UNSET}"}}, false},
			"a variable that is set":        {domain.Request{URL: "http://h/{{given}}"}, false},
			"a variable that is set, empty": {domain.Request{URL: "http://h", Body: &domain.RequestBody{Content: "{{empty}}"}}, false},
		} {
			r := variables.NewResolver(env)
			filled := r.InterpolateRequest(&tc.req)
			err := variables.NotSendable(r, env, filled, "how")
			unset := err != nil && strings.Contains(err.Error(), "CLRSIG_TEST_UNSET is not set")
			// a calculation of a value that is not a number fails for its own reason, which also stops it
			if name == "inside a calculation" {
				unset = err != nil
			}
			if unset != tc.blocked {
				t.Errorf("%s, %s: blocked=%v, want %v (%v)", how, name, unset, tc.blocked, err)
			}
		}
	}
}

func TestAGivenValueReplacesTheUnsetOne(t *testing.T) {
	os.Unsetenv("CLRSIG_TEST_UNSET")
	resolvedOnce, _ := variables.ResolveEnvironment(unsetEnv(), variables.NewEngine(1))
	overridden, err := variables.WithOverrides(resolvedOnce, []string{"token=real", "header=Bearer {{token}}"})
	if err != nil {
		t.Fatal(err)
	}
	req := &domain.Request{URL: "http://h", Headers: []domain.Header{{Name: "A", Value: "{{header}}"}}}
	r := variables.NewResolver(overridden)
	if err := variables.NotSendable(r, overridden, r.InterpolateRequest(req), "how"); err != nil {
		t.Errorf("override: %v", err)
	}
	// a value a step extracted takes the place of the unset one
	r = variables.NewResolver(unsetEnv())
	r.Set("token", "extracted")
	if got := r.InterpolateRequest(&domain.Request{URL: "http://h/{{token}}"}); len(r.TakeUnset()) != 0 || got.URL != "http://h/extracted" {
		t.Errorf("extracted: %s", got.URL)
	}
	// and an assertion filled in after the request does not hold it back
	r = variables.NewResolver(unsetEnv())
	r.InterpolateRequest(&domain.Request{URL: "http://h"})
	r.Interpolate("{{token}}")
	if refs := r.TakeUnset(); len(refs) != 0 {
		t.Errorf("assertion: %v", refs)
	}
}
