// unlistedImports_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// unlistedModule is a program whose go.mod nobody tidied: it imports a package no module in it provides, beside a package of its
// own that is whole.
var unlistedModule = map[string]string{
	"go.mod":       "module example.com/untidy\n\ngo 1.23\n",
	"main.go":      "package main\n\nimport (\n\t\"example.com/untidy/whole\"\n\n\t\"example.org/colors/color\"\n)\n\nfunc main() { color.Green(whole.Text()) }\n",
	"whole/lib.go": "package whole\n\nfunc Text() string { return \"x\" }\n",
}

// TestUnlistedImportFailsTheRun: the C# of a program that imports a package its go.mod does not list cannot build. The run
// ended with "1/1 packages converted" and exit code 0, and the build with CS0246 on the module's first folder. Now it counts the
// package as incomplete, ends with exit code 1, and its last lines name the package and the command. The files stay written.
func TestUnlistedImportFailsTheRun(t *testing.T) {
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOPROXY", "off")

	dir, out := t.TempDir(), t.TempDir()
	writeModuleFiles(t, dir, unlistedModule)

	output, code := runCLIExit(t, dir, "-recurse", "-go2cspath", t.TempDir(), dir, out)
	output = strings.ReplaceAll(output, "\r\n", "\n")

	if code != 1 {
		t.Errorf("exit code %d, want 1", code)
	}

	if !strings.Contains(output, ": 1/2 packages converted (1 incomplete)\n") {
		t.Error("the run must count the program as incomplete, and the package beside it as converted")
	}

	want := "\n" + filepath.Join(dir, "go.mod") + " does not list a package the program imports, so what was written cannot build:\n" +
		"  example.org/colors/color\nRun \"go mod tidy\" in that folder, then convert again.\n"

	if !strings.HasSuffix(output, want) {
		t.Errorf("the run must end with\n%s", want)
	}

	if t.Failed() {
		t.Logf("the run:\n%s", output)
	}

	if _, err := os.Stat(filepath.Join(out, "src", "example.com", "untidy", "main.cs")); err != nil {
		t.Errorf("the files stay written: %v", err)
	}
}

// TestUnlistedImportsLeaveATestRunAlone: -tests -recurse converts through ConvertModule too, and judges its packages itself.
func TestUnlistedImportsLeaveATestRunAlone(t *testing.T) {
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOPROXY", "off")

	dir := t.TempDir()
	writeModuleFiles(t, dir, unlistedModule)

	converter := NewModuleConverter(Options{})
	closure, err := converter.loadClosure(dir)

	if err != nil {
		t.Fatal(err)
	}

	converter.partition(closure)
	converter.buildEdges(closure)

	if got := converter.unlisted["example.com/untidy"]; len(got) != 1 || got[0] != "example.org/colors/color" || len(converter.unlisted) != 1 {
		t.Fatalf("the fixture's unlisted imports: got %q", converter.unlisted)
	}

	if err := converter.finishRun(); err == nil {
		t.Error("a conversion must fail")
	}

	converter.includeTestClosure = true

	if err := converter.finishRun(); err != nil {
		t.Errorf("a test run must go on to its tests: %v", err)
	}
}

// TestFaultyCommandLinesStandAlone: what is wrong with a command line is said without a date before it.
func TestFaultyCommandLinesStandAlone(t *testing.T) {
	dated := regexp.MustCompile(`(?m)^\d{4}/\d\d/\d\d `)
	dir := t.TempDir()

	for want, args := range map[string][]string{
		"Failed to access input file path \"nowhere\"": {"-recurse", "nowhere", t.TempDir()},
		"Invalid -test-action \"fly\"":                 {"-tests", "-test-action", "fly", dir, t.TempDir()},
		"-ref-census requires -stdlib":                 {"-ref-census", "census.tsv", dir, t.TempDir()},
	} {
		output, code := runCLIExit(t, dir, args...)

		if code != 1 || !strings.Contains("\n"+strings.ReplaceAll(output, "\r\n", "\n"), "\n"+want) || dated.MatchString(output) {
			t.Errorf("%q: exit %d, want 1 and a line that begins with %q, with no date:\n%s", args, code, want, output)
		}
	}
}

// TestPackageWithTypeErrorsNamesGo: the warning says that Go refuses the package as well, so a reader looks at the Go first.
func TestPackageWithTypeErrorsNamesGo(t *testing.T) {
	dir := t.TempDir()
	writeModuleFiles(t, dir, map[string]string{"go.mod": "module example.com/a\n\ngo 1.23\n", "main.go": "package main\n\nfunc main() { x := 1 }\n"})

	output, code := runCLIExit(t, dir, "-recurse", "-go2cspath", t.TempDir(), dir, t.TempDir())

	if code != 0 || !strings.Contains(output, "declared and not used: x") || !strings.Contains(output, "Go does not compile this package either") {
		t.Errorf("exit %d, want 0 and a warning that names Go:\n%s", code, output)
	}
}
