// asmStubSummary_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"strings"
	"testing"
)

// asmStubFiles is a module whose package fast picks its functions by processor alone, as fzf's src/algo does: no build
// tag selects a portable file, so each converts to a stub.
var asmStubFiles = map[string]string{
	"go.mod":  "module example.com/finder\n\ngo 1.23\n",
	"main.go": "package main\n\nimport \"example.com/finder/fast\"\n\nfunc main() { println(fast.Has()) }\n",
	"fast/fast.go": "package fast\n\nvar has = cpuHas()\n\nfunc Has() bool { return has }\n\nfunc cpuHas() bool\n\n" +
		"func f6()\nfunc f5()\nfunc f4()\nfunc f3()\nfunc f2()\nfunc f1()\n",
	"fast/fast.s": "",
}

// TestAsmStubsAreNamedAtTheEndOfTheRun: the last lines of a run name the functions it left without a body, once, and say
// what happens when the program calls one. A visitor who converted fzf saw three warnings in the middle of its log, a
// clean build, and a program that stopped at every start (J506).
func TestAsmStubsAreNamedAtTheEndOfTheRun(t *testing.T) {
	const want = "\nFunctions with no Go body: 7 (warning GO2CS2012). The program builds, and stops with NotImplementedException\n" +
		"when it calls one of them; if a package calls one while it initializes, the program stops at every start.\n" +
		"One that is never called does no harm. What to do: https://go2cs.net/DiagnosticCodes.html\n" +
		"  example.com/finder/fast: cpuHas, f1, f2, f3, f4 and 2 more\n"

	// A development build converts against packages named by hand; nothing is restored here.
	t.Setenv("GoStdLibVersion", "1.26.12.2")

	dir := t.TempDir()
	writeModuleFiles(t, dir, asmStubFiles)

	output, code := runCLIExit(t, dir, "-recurse=nuget", "-nuget-map", "off", "-platforms", "linux/amd64", dir, t.TempDir())
	output = strings.ReplaceAll(output, "\r\n", "\n")

	if code != 0 {
		t.Fatalf("the conversion ended with %d:\n%s", code, output)
	}

	if got := strings.Count(output, "warning GO2CS2012: example.com/finder/fast."); got != 7 {
		t.Errorf("each function has a warning of its own where its package converts: want 7, got %d:\n%s", got, output)
	}

	// Only the next step follows (runHint.go).
	if !strings.Contains(output, want+"\nRun it") {
		t.Errorf("the run must end with\n%s\nand the command that starts the program, and it is:\n%s", want, output)
	}
}

// TestAsmStubSummaryNamesEachFunctionOnce: a package converts more than once in a run, and a second summary holds only
// what is new since the first. With nothing recorded there is no summary.
func TestAsmStubSummaryNamesEachFunctionOnce(t *testing.T) {
	savedPending, savedRecorded := asmStubsPending, asmStubsRecorded
	asmStubsPending, asmStubsRecorded = map[string][]string{}, map[string]bool{}
	t.Cleanup(func() { asmStubsPending, asmStubsRecorded = savedPending, savedRecorded })

	if got := takeAsmStubSummary(); got != "" {
		t.Errorf("a run with no stub has no summary, and this one is:\n%s", got)
	}

	recordAsmStub("b/two", "sum")
	recordAsmStub("a/one", "(*T).get")
	recordAsmStub("b/two", "sum")

	if got := takeAsmStubSummary(); !strings.Contains(got, "body: 2 (") || !strings.HasSuffix(got, "\n  a/one: (*T).get\n  b/two: sum\n") {
		t.Errorf("want the two functions, each once and by package:\n%s", got)
	}

	recordAsmStub("b/two", "sum")

	if got := takeAsmStubSummary(); got != "" {
		t.Errorf("a function named before is not named again:\n%s", got)
	}
}
