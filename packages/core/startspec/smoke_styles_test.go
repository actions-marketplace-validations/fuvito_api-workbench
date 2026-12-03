package startspec_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/startspec"
)

// Each path is {name}: the operation, its parameter and what a server that follows the style receives.
var styled = []struct{ name, param, want string }{
	{"simple", `schema: {type: array, items: {type: integer}}, example: [1, 2, 3]`, "1,2,3"},
	{"label", `style: label, explode: false, schema: {type: array, items: {type: integer}}, example: [1, 2, 3]`, ".1,2,3"},
	{"labels", `style: label, explode: true, schema: {type: array, items: {type: integer}}, example: [1, 2, 3]`, ".1.2.3"},
	{"labelone", `style: label, schema: {type: string}, example: "a b"`, ".a%20b"},
	{"matrix", `style: matrix, explode: false, schema: {type: array, items: {type: integer}}, example: [1, 2, 3]`, ";matrix=1,2,3"},
	{"matrixes", `style: matrix, explode: true, schema: {type: array, items: {type: integer}}, example: [1, 2]`, ";matrixes=1;matrixes=2"},
	{"matrixone", `style: matrix, schema: {type: integer}, example: 5`, ";matrixone=5"},
	{"object", `schema: {type: object}, example: {a: 1, b: x}`, "a,1,b,x"},
	{"objects", `explode: true, schema: {type: object}, example: {a: 1, b: x}`, "a=1,b=x"},
	{"matrixobject", `style: matrix, schema: {type: object}, example: {a: 1, b: x}`, ";matrixobject=a,1,b,x"},
	{"matrixobjects", `style: matrix, explode: true, schema: {type: object}, example: {a: 1, b: x}`, ";a=1;b=x"},
	{"comma", `schema: {type: string}, example: "a,b"`, "a%2Cb"},
	{"large", `schema: {type: integer}, example: 1000000`, "1000000"},
	{"largelist", `style: label, schema: {type: array, items: {type: integer}}, example: [25000000, 2]`, ".25000000,2"},
}

var unwritable = []struct{ name, param string }{
	{"commaitem", `schema: {type: array, items: {type: string}}, example: ["a,b", c]`},
	{"dotitem", `style: label, explode: true, schema: {type: array, items: {type: string}}, example: ["1.5", "2"]`},
	{"slashitem", `schema: {type: array, items: {type: string}}, example: ["../x"]`},
	{"empty", `schema: {type: array, items: {type: string}}, example: []`},
	{"nested", `schema: {type: array, items: {type: array, items: {type: string}}}, example: [[a]]`},
	{"dots", `style: label, schema: {type: string}, example: "."`},
}

// A smoke step writes a path parameter the way its style says (CS-RUN-049): up to 0.28.0 an array was
// sent as 1%2C2%2C3 whatever the style, and a correct API refused it.
func TestSmokeStepsWritePathParametersInTheirStyle(t *testing.T) {
	var spec strings.Builder
	spec.WriteString("openapi: 3.0.3\ninfo: {title: Styles, version: '1'}\npaths:\n")
	add := func(name, param string) {
		spec.WriteString("  /" + name + "/{" + name + "}:\n    get:\n      parameters: [{name: " + name + ", in: path, required: true, " + param + "}]\n      responses: {'200': {description: ok}}\n")
	}
	var want []string
	for _, s := range styled {
		add(s.name, s.param)
		want = append(want, "/"+s.name+"/"+s.want)
	}
	for _, s := range unwritable {
		add(s.name, s.param)
	}
	var mu sync.Mutex
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		mu.Lock()
		got = append(got, r.URL.EscapedPath())
		mu.Unlock()
	}))
	defer srv.Close()

	folder := t.TempDir()
	plan, err := startspec.Build(startspec.Source{Data: []byte(spec.String()), Format: "yaml"}, startspec.Options{Server: srv.URL, Smoke: true, Folder: folder})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := startspec.Apply(folder, plan, false); err != nil {
		t.Fatal(err)
	}
	why := reasons(plan)
	for _, s := range unwritable {
		if op := "GET /" + s.name + "/{" + s.name + "}"; !strings.Contains(why[op], "cannot be put into a path") {
			t.Errorf("%s: %q", op, why[op])
		}
	}
	if len(plan.LeftOut) != len(unwritable) {
		t.Errorf("left out: %v", plan.LeftOut)
	}
	for _, sr := range runSmoke(t, folder, plan) {
		if !sr.Passed {
			t.Errorf("%s: %s %+v", sr.Label, sr.Error, sr.Assertions)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("received\n %q\nwant\n %q", got, want)
	}
}
