package openapi_test

import (
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/openapi"
)

const possibleSpec = `openapi: 3.0.3
info: {title: p, version: "1"}
security: [{bearer: []}]
paths:
  /a:
    get:
      operationId: a
      responses:
        "200": {description: no body}
        "404": {description: none}
    head:
      operationId: h
      security: []
      responses: {"200": {description: ok}}
    post:
      operationId: p
      security: [{bearer: []}, {}]
      responses: {"204": {description: done}}
    put:
      operationId: u
      responses:
        "200":
          description: untyped
          content: {application/json: {}}
        "401": {description: who}
    delete:
      operationId: d
      responses:
        "200":
          $ref: "#/components/responses/Used"
        default: {description: anything}
components:
  securitySchemes:
    bearer: {type: http, scheme: bearer}
  responses:
    Used:
      description: ok
      content: {application/json: {schema: {$ref: "#/components/schemas/Pet"}}}
  schemas:
    Pet:
      oneOf: [{$ref: "#/components/schemas/Cat"}]
      discriminator: {propertyName: kind, mapping: {dog: Dog}}
    Cat: {type: object, properties: {name: {$ref: "#/components/schemas/Name/properties/first"}}}
    Dog: {type: object}
    Name: {type: object, properties: {first: {type: string}}}
    Orphan: {type: object, properties: {child: {$ref: "#/components/schemas/OnlyOfOrphan"}}}
    OnlyOfOrphan: {type: string}
    dotted.name: {type: string}
`

func TestInspectListsPossibleProblemsApart(t *testing.T) {
	r := openapi.Inspect([]byte(possibleSpec), "yaml")
	if !r.Loads {
		t.Fatal(r.LoadError)
	}
	got := map[string][]string{}
	for k, i := range r.Issues {
		if i.Severity != openapi.SpecPossible {
			if k > 0 && r.Issues[k-1].Severity == openapi.SpecPossible {
				t.Errorf("possible problems come last: %+v", i)
			}
			continue
		}
		if i.Line == 0 || !strings.Contains(i.Why, "may be intended") {
			t.Errorf("%+v", i)
		}
		got[i.Check] = append(got[i.Check], i.Where)
	}
	for check, want := range map[string]string{
		// referred to only by something nothing refers to, and a name with a dot
		"CS-SPEC-007": "components.schemas.OnlyOfOrphan, components.schemas.Orphan, components.schemas.dotted.name",
		// no body at all and a body without schema; not 204, HEAD or an error response
		"CS-SPEC-008": "GET /a response 200, PUT /a response 200",
		// secured, without 401, 403, 4XX or default; not when security is off or optional
		"CS-SPEC-009": "GET /a",
	} {
		if g := strings.Join(got[check], ", "); g != want {
			t.Errorf("%s: %q, want %q", check, g, want)
		}
	}
	errs, warns := r.Counts()
	if errs != 0 || warns != 0 || r.Possible() != 6 {
		t.Errorf("they are neither errors nor warnings: %d %d %d", errs, warns, r.Possible())
	}
}
