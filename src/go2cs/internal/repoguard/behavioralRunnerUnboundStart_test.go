// behavioralRunnerUnboundStart_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package repoguard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// BehavioralRunner started directly on a non-windows host with GoTargetOS unset builds the windows flavour of the corpus,
// and every program then fails GoHostOfRecord: a mass Output failure that reads like a corpus defect. The runner REFUSES
// that start by name (COORD ruling, 2026-12-11; docs/phase4/PROPOSAL-runner-nonwindows-target.md). This guard holds the
// refusal in place: the decision function names run-behavioral.ps1, and Main calls it and returns nonzero before it
// discovers a single project.

const behavioralRunnerProgram = "src/tests/Behavioral/BehavioralRunner/Program.cs"

// The refusal's condition, verbatim: the start passes on a windows host, or when GoTargetOS is set to anything.
const unboundStartCondition = "hostIsWindows || !string.IsNullOrWhiteSpace(goTargetOS)"

// unboundStartViolations lists, one per problem, how the runner's text fails to refuse an unbound non-windows start.
func unboundStartViolations(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var violations []string

	const decl = "internal static string? UnboundNonWindowsStart(bool hostIsWindows, string? goTargetOS)"
	declAt := strings.Index(text, decl)

	if declAt < 0 {
		return append(violations, "no UnboundNonWindowsStart(bool hostIsWindows, string? goTargetOS) decision function")
	}

	// The function's body: from its declaration to the next member, which is Main.
	body := text[declAt:]
	if end := strings.Index(body, "public static int Main("); end > 0 {
		body = body[:end]
	}

	// The condition itself: refuse only off windows AND with GoTargetOS unset. An inverted or narrowed condition still
	// names the wrapper and still compiles, so the guard pins the decision text (P3, 2026-12-11).
	if !strings.Contains(body, unboundStartCondition) {
		violations = append(violations, "the decision's condition is not "+unboundStartCondition)
	}

	if !strings.Contains(body, "run-behavioral.ps1") {
		violations = append(violations, "the refusal does not name run-behavioral.ps1 as the entry point")
	}

	if !strings.Contains(body, "GoTargetOS") {
		violations = append(violations, "the refusal does not name GoTargetOS")
	}

	const call = `UnboundNonWindowsStart(OperatingSystem.IsWindows(), Environment.GetEnvironmentVariable("GoTargetOS")) is { } refusal`
	callAt := strings.Index(text, call)

	if callAt < 0 {
		return append(violations, "Main does not call UnboundNonWindowsStart on the host and GoTargetOS")
	}

	if after := text[callAt:]; !strings.Contains(firstLines(after, 5), "return 2;") {
		violations = append(violations, "Main does not return nonzero when the start is refused")
	}

	if discover := strings.Index(text, "// ----- discover projects -----"); discover < 0 || discover < callAt {
		violations = append(violations, "the refusal does not come before project discovery")
	}

	return violations
}

func firstLines(text string, n int) string {
	lines := strings.SplitN(text, "\n", n+1)
	if len(lines) > n {
		lines = lines[:n]
	}

	return strings.Join(lines, "\n")
}

func TestBehavioralRunnerRefusesUnboundNonWindowsStart(t *testing.T) {
	root := repoRootFromPackageDir(t)
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(behavioralRunnerProgram)))

	if err != nil {
		t.Fatalf("read %s: %v", behavioralRunnerProgram, err)
	}

	for _, v := range unboundStartViolations(string(data)) {
		t.Errorf("%s: %s", behavioralRunnerProgram, v)
	}
}

// The guard fires, by name, on each way the refusal can be lost: so a green reading above is a measurement.
func TestBehavioralRunnerUnboundStartGuardFires(t *testing.T) {
	root := repoRootFromPackageDir(t)
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(behavioralRunnerProgram)))

	if err != nil {
		t.Fatalf("read %s: %v", behavioralRunnerProgram, err)
	}

	text := strings.ReplaceAll(string(data), "\r\n", "\n")

	cases := []struct {
		name, old, new, want string
	}{
		{"condition inverted", unboundStartCondition, "hostIsWindows && !string.IsNullOrWhiteSpace(goTargetOS)", "the decision's condition is not"},
		{"no entry point named", "src/tests/Behavioral/run-behavioral.ps1", "the wrapper", "does not name run-behavioral.ps1"},
		{"call removed", `UnboundNonWindowsStart(OperatingSystem.IsWindows(), Environment.GetEnvironmentVariable("GoTargetOS")) is { } refusal`, "false", "does not call UnboundNonWindowsStart"},
		{"warn only", "Console.Error.WriteLine(refusal);\n                return 2;", "Console.Error.WriteLine(refusal);", "does not return nonzero"},
	}

	for _, c := range cases {
		if !strings.Contains(text, c.old) {
			t.Fatalf("%s: the control's anchor %q is not in %s", c.name, c.old, behavioralRunnerProgram)
		}

		got := strings.Join(unboundStartViolations(strings.Replace(text, c.old, c.new, 1)), "; ")

		if !strings.Contains(got, c.want) {
			t.Errorf("%s: want a violation naming %q, got %q", c.name, c.want, got)
		}
	}
}
