package main

import (
	"fmt"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/openapi"
)

// maxPerCheck is how many findings of one check the text output lists: a large published spec has
// hundreds of the same kind. JSON holds them all.
const maxPerCheck = 20

// inspectSpecFile reports on an OpenAPI document itself. A spec that cannot be fetched is the error;
// one that is refused is a report that says so.
func inspectSpecFile(src string) (*openapi.Report, error) {
	data, format, err := fetchSpec(src)
	if err != nil {
		return nil, err
	}
	report := openapi.Inspect(data, format)
	return &report, nil
}

func specCounts(report *openapi.Report) (errs, warns int) {
	for _, i := range report.Issues {
		if i.Severity == openapi.SpecError {
			errs++
		} else {
			warns++
		}
	}
	return errs, warns
}

func specSentence(i openapi.SpecIssue) string {
	what := i.What
	if !strings.HasSuffix(what, ".") {
		what += "."
	}
	if i.Line > 0 {
		what += fmt.Sprintf(" (line %d)", i.Line)
	}
	return fmt.Sprintf("[%s] %s", i.Check, what)
}

// writeSpecText lists a report: the findings by check, with why and how to fix said once for each
// check, and a count. For a refused spec the count comes first; for one that loads it comes last,
// so that "OK" is still followed by the first finding, which scripts match.
func writeSpecText(sb *strings.Builder, report *openapi.Report, strict bool) {
	errs, warns := specCounts(report)
	count := fmt.Sprintf("%d error%s, %d warning%s", errs, plural(errs), warns, plural(warns))
	if report.Loads {
		defer sb.WriteString("  loads: " + count + "\n")
	} else {
		sb.WriteString("  does not load: " + count + " found in one pass; there may be more\n")
	}

	total := map[string]int{}
	for _, i := range report.Issues {
		total[i.Severity+i.Check]++
	}
	shown := map[string]int{}
	for _, i := range report.Issues {
		label := ""
		switch {
		case i.Severity == openapi.SpecError && !report.Loads:
			label = "error: "
		case i.Severity != openapi.SpecError && strict:
			label = "warning: "
		case i.Severity != openapi.SpecError:
			label = "note: "
		}
		key := i.Severity + i.Check
		shown[key]++
		switch n := shown[key]; {
		case n == 1:
			fmt.Fprintf(sb, "  %s%s Why: %s Fix: %s\n", label, specSentence(i), i.Why, i.Fix)
		case n <= maxPerCheck:
			fmt.Fprintf(sb, "  %s%s\n", label, specSentence(i))
		}
		if shown[key] == total[key] && total[key] > maxPerCheck {
			fmt.Fprintf(sb, "  ... and %d more of %s (--format json lists them all)\n", total[key]-maxPerCheck, i.Check)
		}
	}
}
