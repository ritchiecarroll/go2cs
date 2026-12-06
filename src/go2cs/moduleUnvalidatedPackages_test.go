// moduleUnvalidatedPackages_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the record half of COORD's ruling of 2026-10-13 on the go-cmp dry run (gap 1). A -tests -recurse
// run whose tested package did not validate wrote MODULE.md from the pages it HAD: go-cmp v0.7.0 at the
// default -test-timeout lost its root package `cmp` to the package deadline, and MODULE.md read
// "409 matched across 4 package(s)" with no line about cmp at all. MODULE.md is what a module pack ships
// as VALIDATION.md, so it now names every tested package that did not validate, and a page left on disk
// by an earlier run of that package is not summed as if this run had validated it. The pack's binding
// refuses such a package (src/tools/nugetgo/Test-NugetgoValidationBinding.ps1).
//
// The same ruling's item 4: the console summary printed an aggregate roll-up's class as an empty entry,
// "(, runtime-capability)", where the proof page names it `aggregate`.

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModuleSummaryNamesTheTestedPackagesThatDidNotValidate(t *testing.T) {
	temp := t.TempDir()
	root, _ := fakeCheckout(t, filepath.Join(temp, "repo"))
	outRoot := filepath.Join(root, "modout")

	emit := func(importPath string) {
		t.Helper()

		comparison := testComparison{
			Package: importPath, Status: "validated", Matched: true,
			Go: map[string]string{"TestA": "pass"}, CSharp: map[string]string{"TestA": "pass"},
		}
		manifest := testManifest{PackageImportPath: importPath, ModulePath: "example.com/mod", GoVersion: "go1.24.13"}
		output := filepath.Join(append([]string{outRoot, "src"}, strings.Split(importPath, "/")...)...)

		if err := emitValidationProofPage(output, comparison, manifest, nil, nil, Options{targetPlatform: "linux/amd64"}); err != nil {
			t.Fatalf("emitValidationProofPage(%s): %v", importPath, err)
		}
	}

	// The root package validated in an EARLIER run into this root, so its page is on disk; this run's
	// comparison of it failed. The sub package validated in this run.
	emit("example.com/mod")
	emit("example.com/mod/sub")

	reason := `test action "all": Go/C# test comparison failed: TestDiff/Transformer/CyclicString: Go="pass" C#="fail (in flight at the package deadline)"` +
		"\n{\"package\":\"example.com/mod\",\"action\":\"run\"}"

	if err := recordUnvalidatedModulePackages(outRoot, "example.com/mod", map[string]string{"example.com/mod": reason}); err != nil {
		t.Fatalf("recordUnvalidatedModulePackages: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(outRoot, "validation", "example.com", "mod", "MODULE.md"))
	if err != nil {
		t.Fatal(err)
	}

	module := strings.ReplaceAll(string(data), "\r", "")

	for _, want := range []string{
		"| `example.com/mod/sub` | 1 | 0 |",
		"**Total: 1 matched · 0 disclosed** across 1 package(s).",
		"## Packages that did not validate",
		"- `example.com/mod`: test action \"all\": Go/C# test comparison failed: TestDiff/Transformer/CyclicString: " +
			"Go=\"pass\" C#=\"fail (in flight at the package deadline)\"\n",
	} {
		if !strings.Contains(module, want) {
			t.Errorf("MODULE.md: want %q in:\n%s", want, module)
		}
	}

	if strings.Contains(module, "| `example.com/mod` |") {
		t.Errorf("MODULE.md sums a page this run did not validate (an earlier run's page of a package that failed now):\n%s", module)
	}

	if strings.Contains(module, `{"package"`) {
		t.Errorf("MODULE.md carries more than the reason's first line:\n%s", module)
	}

	// A later run in which every package validates writes no such section.
	emit("example.com/mod")

	data, err = os.ReadFile(filepath.Join(outRoot, "validation", "example.com", "mod", "MODULE.md"))
	if err != nil {
		t.Fatal(err)
	}

	if module := string(data); strings.Contains(module, "did not validate") || !strings.Contains(module, "| `example.com/mod` |") {
		t.Errorf("a run in which every package validates must list each one and no failure:\n%s", module)
	}
}

func TestAnUnvalidatedPackagesLongReasonIsClipped(t *testing.T) {
	got := unvalidatedReasonLine(strings.Repeat("x", 500) + "\nsecond line")

	if strings.Contains(got, "second line") || len([]rune(got)) > unvalidatedReasonLimit+1 || !strings.HasSuffix(got, "…") {
		t.Errorf("want the first line clipped to %d runes and an ellipsis, got %d runes: %q", unvalidatedReasonLimit, len([]rune(got)), got)
	}

	if got := unvalidatedReasonLine("  short reason  \n"); got != "short reason" {
		t.Errorf("a short reason is kept whole and trimmed, got %q", got)
	}
}

func TestOnlyAComparingUnfilteredRunRecordsUnvalidatedPackages(t *testing.T) {
	for _, c := range []struct {
		action, filter string
		want           bool
	}{
		{"all", "", true},
		{"compare", "", true},
		{"convert", "", false},
		{"build", "", false},
		{"run", "", false},
		{"all", "^TestA$", false},
	} {
		if got := recordsUnvalidatedPackages(Options{testAction: c.action, testFilter: c.filter}); got != c.want {
			t.Errorf("action %q filter %q: recordsUnvalidatedPackages = %v, want %v", c.action, c.filter, got, c.want)
		}
	}
}

func TestTheConsoleSummaryNamesTheAggregateRollUp(t *testing.T) {
	disclosures := map[string]testDisclosure{
		"TestDiff/Comparer/MapKeyPointer": {Name: "TestDiff/Comparer/MapKeyPointer", Class: "runtime-capability"},
		"TestDiff/Reporter/LargeMapKey":   {Name: "TestDiff/Reporter/LargeMapKey", Class: "runtime-capability"},
	}

	got := strings.Join(disclosedClassList([]string{"TestDiff", "TestDiff/Comparer/MapKeyPointer", "TestDiff/Reporter/LargeMapKey"}, disclosures), ", ")

	if got != "aggregate, runtime-capability" {
		t.Errorf("classes: got %q, want %q (the roll-up's class is `aggregate`, as the proof page names it)", got, "aggregate, runtime-capability")
	}
}

// TestPhaseBOutcomeNamesTheProjectAndItsCodes (D2): a tested package's outcome line, which phase B prints when the
// package finishes and MODULE.md names it by, says which PROJECT did not build (the production project or the test
// project) and its first error codes with counts. MSBuild repeats each error in its closing summary, and the repeat is
// not counted twice. Before it the summary carried the whole error text and MODULE.md its first line, which named
// neither the project nor a code: x/net's icmp, html and http2 read alike.
func TestPhaseBOutcomeNamesTheProjectAndItsCodes(t *testing.T) {
	prodLine := "/o/src/x/icmp/ipv4.cs(10,5): error CS1503: Argument 1: cannot convert [/o/src/x/icmp/example.x.icmp.csproj]"
	testLine := "/o/src/x/icmp/a_test.cs(3,1): error CS0234: The type or namespace name 'http2' does not exist [/o/src/x/icmp/example.x.icmp.tests.csproj::TargetFramework=net10.0]"
	buildOutput := strings.Join([]string{
		"dotnet publish x failed: exit status 1",
		prodLine,
		strings.Replace(prodLine, "(10,5)", "(11,5)", 1),
		prodLine, // MSBuild's closing summary repeats it
		testLine,
		"Build FAILED.",
	}, "\n")

	cases := []struct {
		name   string
		err    error
		action string
		want   string
	}{
		{"validated", nil, "all", "validated"},
		{"converted", nil, "convert", "converted"},
		{"refused", fmt.Errorf("conversion: %w", &packageRefusal{code: "GO2CS2013", err: errors.New("shape")}), "all", "not converted: refused (GO2CS2013)"},
		{"not built", fmt.Errorf("test action %q: %w", "all", errors.New(buildOutput)), "all",
			"not built: production project example.x.icmp.csproj: CS1503:2; test project example.x.icmp.tests.csproj: CS0234:1"},
		{"conversion failed", errors.New("conversion: Failed to convert package tests in \"/m/a\": resolve test project dependency \"b\"\ndetail"), "all",
			"conversion failed: Failed to convert package tests in \"/m/a\": resolve test project dependency \"b\""},
		{"failing", errors.New("test action \"all\": Go/C# test comparison failed: TestX: Go=\"pass\" C#=\"fail\""), "all",
			"failing: TestX: Go=\"pass\" C#=\"fail\""},
	}

	for _, c := range cases {
		if got := phaseBOutcome(c.err, c.action); got != c.want {
			t.Errorf("%s: phaseBOutcome = %q\nwant %q", c.name, got, c.want)
		}
	}
}
