package redact_test

import (
	"testing"

	"github.com/fuvito/api-workbench/packages/core/redact"
)

func TestHideValuesLeavesVariableNamesAlone(t *testing.T) {
	names := []string{"shopToken", "shop", "other"}
	for in, want := range map[string]string{
		`no value for {{shopToken}}`:     `no value for {{shopToken}}`,
		`extraction "shopToken": failed`: `extraction "shopToken": failed`,
		`password shop was refused`:      `password *** was refused`,
		`{{shop}}`:                       `{{***}}`,
		// only the whole name: anything else that holds the secret is masked
		`shopTokens myshopToken shop-secret`: `***Tokens my***Token ***-secret`,
		`shopshopToken`:                      `******Token`,
		`é shopToken, shop`:                  `é shopToken, ***`,
	} {
		if got := redact.HideValues(in, []string{"shop"}, names, "***"); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
	if got := redact.HideValues("abcd abc", []string{"abc", "abcd"}, nil, "*"); got != "* *" {
		t.Errorf("the longer secret first: %q", got)
	}
}
