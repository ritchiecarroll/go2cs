// goHostFatal_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package repoguard

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// On some windows hosts Go's own program dies in a hardware fault's delivery (golang/go#81238), and the behavioral
// harnesses then compare with a rebuild of it that has a larger stack reserve (src/tests/GoHostFatal.cs). These guards
// hold what a green run cannot show: both harnesses take that route, and the installed runtime still has the constant
// the rebuild changes.

const goHostFatalSource = "src/tests/GoHostFatal.cs"

// The two harnesses that run a row's Go program, each with the project file that links goHostFatalSource.
var goReferenceHarnesses = []struct{ source, project string }{
	{"src/tests/Behavioral/BehavioralRunner/Program.cs", "src/tests/Behavioral/BehavioralRunner/BehavioralRunner.csproj"},
	{"src/tests/Behavioral/BehavioralTests/OutputComparisonTests.cs", "src/tests/Behavioral/BehavioralTests/BehavioralTests.csproj"},
}

// A run of the Go program that does not go through GoHostFatal.Reference.
var directGoReferenceRun = regexp.MustCompile(`Exec\(goExe\b`)

// The call, with the host it applies to: windows, and no other.
var goReferenceCall = regexp.MustCompile(`GoHostFatal\.Reference\(goExe, [^\n]*OperatingSystem\.IsWindows\(\),`)

func goReferenceViolations(source, project string) []string {
	var violations []string

	if !goReferenceCall.MatchString(source) {
		violations = append(violations, "no GoHostFatal.Reference(goExe, ..., OperatingSystem.IsWindows(), ...) call")
	}

	if directGoReferenceRun.MatchString(source) {
		violations = append(violations, "runs the Go program directly")
	}

	if !strings.Contains(project, `Include="../../GoHostFatal.cs"`) {
		violations = append(violations, "the project does not link GoHostFatal.cs")
	}

	return violations
}

func TestGoHostFatalHarnessesShareTheReference(t *testing.T) {
	for _, harness := range goReferenceHarnesses {
		source, project := readRepoFile(t, harness.source), readRepoFile(t, harness.project)

		for _, violation := range goReferenceViolations(source, project) {
			t.Errorf("%s: %s", harness.source, violation)
		}

		ungated := goReferenceCall.ReplaceAllStringFunc(source, func(call string) string {
			return strings.Replace(call, "OperatingSystem.IsWindows()", "true", 1)
		})

		// The guard fires on each way the route can be lost.
		for _, planted := range []struct{ name, source, project, want string }{
			{"host gate dropped", ungated, project, "no GoHostFatal.Reference"},
			{"direct run", source + "\nExec(goExe, null, workDir, 1);", project, "directly"},
			{"not linked", source, strings.ReplaceAll(project, "GoHostFatal.cs", "Other.cs"), "does not link"},
		} {
			if got := strings.Join(goReferenceViolations(planted.source, planted.project), "; "); !strings.Contains(got, planted.want) {
				t.Errorf("%s, %s: the guard reported %q, want %q in it", harness.source, planted.name, got, planted.want)
			}
		}
	}
}

// The runner's PASS line counts the rows compared with a rebuilt Go program, and the hosted verdict repeats the count by
// matching those words: reworded on one side only, a bad host would read as a clean run.
func TestGoHostFatalCountReachesTheVerdict(t *testing.T) {
	const words = "COMPARED WITH A REBUILT GO PROGRAM"

	for _, file := range []string{goReferenceHarnesses[0].source, ".github/bf-verdict.ps1"} {
		if !strings.Contains(readRepoFile(t, file), words) {
			t.Errorf("%s does not have %q", file, words)
		}
	}
}

// The rebuild replaces one constant expression of runtime/stack.go. A Go release that changes it makes the rebuild
// impossible, which would show only on a bad host. When the release carries the fix (golang/go#82977 for 1.26), remove
// GoHostFatal.cs and these guards instead of moving the text.
func TestGoHostFatalOverlayAnchorsInTheRuntime(t *testing.T) {
	match := regexp.MustCompile(`const string StackReserve = "([^"]+)";`).FindStringSubmatch(readRepoFile(t, goHostFatalSource))

	if match == nil {
		t.Fatalf("%s: no StackReserve constant", goHostFatalSource)
	}

	out, err := exec.Command("go", "env", "GOROOT").Output()

	if err != nil {
		t.Fatalf("go env GOROOT: %v", err)
	}

	stackSource := filepath.Join(strings.TrimSpace(string(out)), "src", "runtime", "stack.go")
	data, err := os.ReadFile(stackSource)

	if err != nil {
		t.Fatalf("read the runtime's stack.go: %v", err)
	}

	if n := strings.Count(string(data), match[1]); n != 1 {
		t.Errorf("runtime/stack.go has %q %d times, want 1: the rebuild cannot change the stack reserve", match[1], n)
	}
}
