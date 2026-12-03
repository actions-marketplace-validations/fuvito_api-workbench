package checks_test

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/checks"
)

var (
	reID     = regexp.MustCompile(`^CS-(RESP|REQ|RUN|PROBE|NC|SPEC)-\d{3}$`)
	reDocRow = regexp.MustCompile(`(?m)^\| (CS-[A-Z]+-\d{3}) \|`)
)

// docOnly lists the rows of the catalog that describe a behaviour, a coverage signal, a diff or a
// known gap rather than a finding in a run. A new row must be either in checks.All() or here,
// on purpose.
var docOnly = map[string]bool{
	"CS-REQ-003":   true, // what a generated request carries
	"CS-RUN-004":   true, // spec cannot be read (the run does not start)
	"CS-RUN-005":   true,
	"CS-RUN-006":   true, // new violation against a baseline
	"CS-RUN-007":   true,
	"CS-RUN-008":   true,
	"CS-RUN-009":   true,
	"CS-RUN-010":   true,
	"CS-RUN-011":   true, // what reports quote from a response
	"CS-RUN-012":   true, // several problems in one answer, each matched by the baseline
	"CS-RUN-013":   true, // a schema assertion with nothing to check fails
	"CS-RUN-014":   true, // writes through the MCP conform tool
	"CS-RUN-015":   true, // validate reports an unknown HTTP method
	"CS-RUN-016":   true, // clrsig request does not send an undefined value
	"CS-RUN-017":   true, // the coverage gate and its reports
	"CS-RUN-018":   true, // bundle run does not send the export placeholder
	"CS-RUN-019":   true, // an unsupported schemaVersion is refused
	"CS-RUN-020":   true, // no command sends the export placeholder
	"CS-RUN-021":   true, // which spec coverage belongs to
	"CS-RUN-022":   true, // import warnings
	"CS-RUN-023":   true, // the app does not send an undefined value
	"CS-RUN-024":   true, // a misspelled key is refused
	"CS-RUN-025":   true, // a save in the app keeps what the file holds
	"CS-RUN-026":   true, // the MCP scenario tool checks the right spec
	"CS-RUN-027":   true, // reports state what limited the run
	"CS-RUN-028":   true, // the app tells apart not sent, cancelled and a network error
	"CS-RUN-029":   true, // network errors are explained
	"CS-RUN-030":   true, // a split spec says what to do
	"CS-RUN-031":   true, // the GitHub Action passes each input on
	"CS-RUN-032":   true, // the address does not decide the cause of a network error
	"CS-RUN-033":   true, // run refuses a spec it cannot load
	"CS-RUN-034":   true, // a run that sent nothing is not a pass
	"CS-RUN-035":   true, // reports say what was not compared
	"CS-RUN-036":   true, // a request that uses an unset ${NAME} is not sent
	"CS-RUN-037":   true, // a setup extraction is never read as a reference
	"CS-RUN-038":   true, // MCP run_scenario sends writes only when allowed twice
	"CS-RUN-039":   true, // MCP attaches files only from the folders the server was given
	"CS-RUN-040":   true, // MCP ping, unreadable messages and missing arguments
	"CS-RUN-041":   true, // the app runs only with the chosen environment
	"CS-RUN-042":   true, // a run log row shows its own run
	"CS-RUN-043":   true, // a later pass does not hide an earlier failure in the run log summary
	"CS-RUN-044":   true, // a later pass can hide an earlier failure in coverage
	"CS-RUN-045":   true, // MCP tools read files only inside one root
	"CS-RUN-046":   true, // MCP reads only allowed process variables
	"CS-RUN-047":   true, // MCP connects only to allowed hosts
	"CS-RUN-048":   true, // MCP replies mark and shorten what a tested server says
	"CS-RUN-049":   true, // smoke steps write a path parameter in its style
	"CS-RUN-050":   true, // large numbers are written in full, not as 1e+06
	"CS-RUN-051":   true, // whole numbers above 2^53: kept in scenario files, lost from a spec
	"CS-RUN-052":   true, // no baseline is recorded from a run nothing answered
	"CS-RUN-053":   true, // an operation without an answer fixes nothing in a baseline
	"CS-RUN-054":   true, // recording keeps the entries of what got no answer
	"CS-RUN-055":   true, // a variable name holding a secret value stays readable
	"CS-RUN-056":   true, // the app and clrsig send the same cookies
	"CS-SPEC-004":  true, // a web page given as a spec is said to be one
	"CS-NET-001":   true, // explanations of network failures
	"CS-NET-002":   true,
	"CS-NET-003":   true,
	"CS-NET-004":   true,
	"CS-SPEC-010":  true, // a gap of the app, not a check
	"CS-HINT-001":  true, // explanations that use the run or the response
	"CS-HINT-002":  true,
	"CS-HINT-003":  true,
	"CS-PROBE-005": true, // probes follow the filters
}

func TestIDsAreUniqueAndWellFormed(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range checks.All() {
		if !reID.MatchString(c.ID) {
			t.Errorf("%q does not follow the ID scheme", c.ID)
		}
		if seen[c.ID] {
			t.Errorf("%s is defined twice", c.ID)
		}
		seen[c.ID] = true
		if c.Title == "" {
			t.Errorf("%s has no title", c.ID)
		}
		switch c.Severity {
		case checks.Failure, checks.Warning, checks.Note:
		default:
			t.Errorf("%s has severity %q", c.ID, c.Severity)
		}
		if c.Area == "" {
			t.Errorf("%s has no area", c.ID)
		}
	}
}

func TestEveryNotCheckedRowIsANote(t *testing.T) {
	for _, c := range checks.All() {
		if c.Area == checks.AreaNotChecked && c.Severity != checks.Note {
			t.Errorf("%s is a not-checked outcome and must be a note, not %s", c.ID, c.Severity)
		}
	}
}

func TestSeverityOfUnknownIsFailure(t *testing.T) {
	if got := checks.SeverityOf(""); got != checks.Failure {
		t.Errorf("unknown ID: got %s, want failure", got)
	}
	if got := checks.SeverityOf("CS-NC-001"); got != checks.Note {
		t.Errorf("CS-NC-001: got %s, want note", got)
	}
}

func TestAllReturnsACopy(t *testing.T) {
	a := checks.All()
	a[0].Title = "changed"
	if checks.All()[0].Title == "changed" {
		t.Error("All() exposes the internal list")
	}
}

// The catalog document and the list must agree in both directions.
func TestListAndCatalogDocumentAgree(t *testing.T) {
	path := filepath.Join("..", "..", "..", "apps", "desktop", "wails", "help", "what-we-check.md")
	doc, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	inDoc := map[string]bool{}
	for _, m := range reDocRow.FindAllStringSubmatch(string(doc), -1) {
		inDoc[m[1]] = true
	}
	inList := map[string]bool{}
	for _, c := range checks.All() {
		inList[c.ID] = true
		if !inDoc[c.ID] {
			t.Errorf("%s is in checks.All() but has no row in what-we-check.md", c.ID)
		}
	}
	var missing []string
	for id := range inDoc {
		if inList[id] || docOnly[id] {
			continue
		}
		switch {
		case regexp.MustCompile(`^CS-(COV|DIFF|IMP|GAP)-`).MatchString(id):
			continue
		}
		missing = append(missing, id)
	}
	sort.Strings(missing)
	for _, id := range missing {
		t.Errorf("%s is in what-we-check.md but neither in checks.All() nor in the documentation-only list of this test", id)
	}
}
