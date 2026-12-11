package main

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/fuvito/api-workbench/packages/core/clispec"
)

// cobraFor returns the real cobra command for a catalogued command name; a sub-command is
// named with its whole path ("coverage quality").
func cobraFor(t *testing.T, name string) *cobra.Command {
	t.Helper()
	words := strings.Fields(name)
	cmd, rest, err := newRootCmd().Find(words)
	if err != nil || len(rest) != 0 || cmd.Parent() == nil {
		t.Fatalf("catalog command %q is not a command of the CLI (found %v, left over %v, err %v)", name, cmd.Name(), rest, err)
	}
	return cmd
}

func wantFlagType(in clispec.Input) string {
	if in.Repeatable {
		return "stringArray"
	}
	switch in.Kind {
	case clispec.KindBool:
		return "bool"
	case clispec.KindInt:
		return "int"
	}
	return "string"
}

// The desktop CLI Command Builder is driven by the clispec catalog. If a flag is added,
// renamed or removed in the CLI without updating the catalog, this test fails.
func TestCatalogMatchesCobra(t *testing.T) {
	for _, spec := range clispec.All() {
		spec := spec
		t.Run(spec.Name, func(t *testing.T) {
			cmd := cobraFor(t, spec.Name)

			if got := cmd.CommandPath(); got != "clrsig "+spec.Name && !strings.HasSuffix(got, " "+spec.Name) {
				t.Errorf("cobra command is %q, catalog says %q", got, spec.Name)
			}

			wantArgs := 0
			for _, word := range strings.Fields(cmd.Use)[1:] {
				if (strings.HasPrefix(word, "<") || strings.HasPrefix(word, "[")) && word != "[flags]" && word != "[more...]" && !(word == "[command]" && cmd.HasSubCommands()) {
					wantArgs++
				}
			}
			if got := len(spec.Positionals()); got != wantArgs {
				t.Errorf("cobra Use %q has %d argument(s), catalog has %d", cmd.Use, wantArgs, got)
			}

			inCatalog := map[string]bool{}
			for _, in := range spec.Flags() {
				inCatalog[in.Name] = true
				f := cmd.Flags().Lookup(in.Name)
				if f == nil {
					t.Errorf("catalog flag --%s does not exist on `clrsig %s`", in.Name, spec.Name)
					continue
				}
				if f.Shorthand != in.Short {
					t.Errorf("--%s: shorthand is %q in cobra, %q in catalog", in.Name, f.Shorthand, in.Short)
				}
				wantDefault := in.Default
				if in.Repeatable {
					wantDefault = "[]"
				}
				if f.DefValue != wantDefault {
					t.Errorf("--%s: default is %q in cobra, %q in catalog", in.Name, f.DefValue, wantDefault)
				}
				if got := f.Value.Type(); got != wantFlagType(in) && !(in.Kind == clispec.KindInt && got == "int64") && !(in.Repeatable && got == "stringSlice") {
					t.Errorf("--%s: cobra type is %q, catalog kind %q expects %q", in.Name, got, in.Kind, wantFlagType(in))
				}
				if in.Kind == clispec.KindEnum {
					for _, v := range in.Enum {
						if !strings.Contains(f.Usage, v) {
							t.Errorf("--%s: catalog allows %q but the flag help does not mention it: %q", in.Name, v, f.Usage)
						}
					}
				}
			}

			cmd.Flags().VisitAll(func(f *pflag.Flag) {
				if f.Name == "help" || f.Hidden {
					return
				}
				if !inCatalog[f.Name] {
					t.Errorf("`clrsig %s` has --%s but the catalog does not (add it to packages/core/clispec/catalog.go)", spec.Name, f.Name)
				}
			})
		})
	}
}

// A catalog example is a command the real CLI accepts: the builder shows people these values
// as what to type, so a wrong one teaches something false.
func TestCatalogExamplesAreAcceptedByTheCLI(t *testing.T) {
	sample := func(in clispec.Input) string {
		switch {
		case in.Example != "":
			return in.Example
		case len(in.Enum) > 0:
			return in.Enum[0]
		case in.Kind == clispec.KindInt:
			return "1"
		}
		return "x"
	}
	for _, spec := range clispec.All() {
		for _, all := range []bool{false, true} {
			line := "clrsig " + spec.Name
			for _, in := range spec.Positionals() {
				line += " " + sample(in)
			}
			for _, in := range spec.Flags() {
				if in.Deferred || (!all && !in.Required) {
					continue
				}
				line += " --" + in.Name
				if in.Kind != clispec.KindBool {
					line += " " + sample(in)
				}
			}
			if problem := checkCommandLine(line); problem != "" {
				t.Errorf("%s (every input: %v): the CLI refuses %q: %s", spec.Name, all, line, problem)
			}
		}
	}
}

// Commands the builder only explains still have to exist, or the note would point at nothing.
func TestCatalogNotesNameRealCommands(t *testing.T) {
	for _, n := range clispec.Notes() {
		if n.Goal == "" || n.Why == "" || len(n.Example) == 0 {
			t.Errorf("note %q is incomplete: %+v", n.Name, n)
		}
		for _, line := range n.Example {
			if problem := checkCommandLine(line); problem != "" {
				t.Errorf("note %q: the CLI refuses %q: %s", n.Name, line, problem)
			}
		}
	}
}
