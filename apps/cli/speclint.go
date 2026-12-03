package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/redact"
	"github.com/fuvito/api-workbench/packages/core/reporting"
	"github.com/spf13/cobra"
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
	errs, warns := report.Counts()
	count := fmt.Sprintf("%d error%s, %d warning%s", errs, plural(errs), warns, plural(warns))
	possible := ""
	if n := report.Possible(); n > 0 {
		possible = fmt.Sprintf(", %d possible problem%s (may or may not be errors)", n, plural(n))
	}
	if report.Loads {
		defer sb.WriteString("  loads: " + count + possible + "\n")
	} else {
		sb.WriteString("  does not load: " + count + " found in one pass; there may be more" + possible + "\n")
	}

	total := map[string]int{}
	for _, i := range report.Issues {
		total[i.Severity+i.Check]++
	}
	shown := map[string]int{}
	for _, i := range report.Issues {
		label := ""
		switch {
		case i.Severity == openapi.SpecPossible:
			label = "possible: "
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

// writeSpecReport writes the report of a spec as a page. Exit codes are those of the text output.
func writeSpecReport(cmd *cobra.Command, source, format, outputFile string, strict bool) error {
	report, err := inspectSpecFile(source)
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "Error: %s: %v\n", redact.Credentials(source), err)
		return &exitError{1}
	}
	var page []byte
	if format == "html" {
		if page, err = reporting.SpecHTML(source, report); err != nil {
			return fmt.Errorf("writing the report: %w", err)
		}
	} else {
		page = reporting.SpecMarkdown(source, report)
	}
	if outputFile == "" {
		fmt.Fprint(cmd.OutOrStdout(), string(page))
	} else {
		if err := os.MkdirAll(filepath.Dir(outputFile), 0o755); err != nil {
			return fmt.Errorf("creating output directory: %w", err)
		}
		if err := os.WriteFile(outputFile, page, 0o644); err != nil {
			return fmt.Errorf("writing output file: %w", err)
		}
	}
	if errs, warns := report.Counts(); !report.Loads || errs > 0 || strict && warns > 0 {
		return &exitError{1}
	}
	return nil
}
