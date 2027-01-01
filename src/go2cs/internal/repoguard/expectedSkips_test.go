// expectedSkips_test.go - Gbtc
// Copyright © 2027 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package repoguard

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// A whole run of GolibTests must skip exactly the tests that src/tests/GolibTests/ExpectedSkips/<rid>.txt names, so a
// list that misses a renamed or a new test makes that platform's run red although no test failed. win-arm64's list did
// so through the whole 1.26.12.3 release (hosted run 52675352912): one test had a new name and two were new, and only
// the other lists followed. These guards read both faults from the sources.

const expectedSkipsFolder = "src/tests/GolibTests/ExpectedSkips"

// The two lists of each operating system: the x64 one and the arm64 one.
var expectedSkipsPairs = [][2]string{{"win-x64", "win-arm64"}, {"linux-x64", "linux-arm64"}, {"osx-x64", "osx-arm64"}}

// The tests whose skip depends on the processor, which alone may stand in one list of a pair.
var processorSkips = map[string]bool{
	"AnEmptyOrNonCpuGodebugLeavesEveryFlagAlone":       true,
	"AnX64ProcessLeavesArm64Unfilled":                  true,
	"AppleSiliconTakesAlginitsArm64Branch":             true,
	"Arm64CpuAesOffClearsHasAesAndNothingElse":         true,
	"Arm64RegistersCpuArm64GosOptionTable":             true,
	"CpuAesOffClearsHasAesAndNothingElse":              true,
	"DarwinArm64OsInitSetsGosFeaturesAndHoldsDitFalse": true,
	"LinuxArm64OsInitMapsTheKernelsHwcapAsGoDoes":      true,
	"RuntimeX86FlagsMatchInternalCpu":                  true,
	"RuntimeX86HasAVXIsTrueOnAnAVXHost":                true,
	"TheDispatchersHashUnderTheProcessSchedule":        true,
}

var golibTestMethod = regexp.MustCompile(`(?m)^\s*public\s+(?:(?:static|async|unsafe)\s+)*(?:void|Task)\s+(\w+)\(`)

// expectedSkipNames reads a list's test names. A '?' before a name marks a test that may skip or run.
func expectedSkipNames(list string) map[string]bool {
	names := map[string]bool{}

	for _, line := range strings.Split(list, "\n") {
		if fields := strings.Fields(line); len(fields) > 0 && !strings.HasPrefix(fields[0], "#") {
			names[strings.TrimPrefix(fields[0], "?")] = true
		}
	}

	return names
}

// unknownSkips names the listed tests that no source declares.
func unknownSkips(listed, declared map[string]bool) []string {
	var unknown []string

	for name := range listed {
		if !declared[name] {
			unknown = append(unknown, name)
		}
	}

	sort.Strings(unknown)
	return unknown
}

// unpairedSkips names the tests that one list of a pair has and the other lacks, less those of the processor.
func unpairedSkips(x64, arm64 map[string]bool) []string {
	var unpaired []string

	for _, side := range [][2]map[string]bool{{x64, arm64}, {arm64, x64}} {
		for name := range side[0] {
			if !side[1][name] && !processorSkips[name] {
				unpaired = append(unpaired, name)
			}
		}
	}

	sort.Strings(unpaired)
	return unpaired
}

func TestExpectedSkipsNameTestsThatExist(t *testing.T) {
	sources, err := filepath.Glob(filepath.Join(repoRootFromPackageDir(t), "src", "tests", "GolibTests", "*.cs"))

	if err != nil {
		t.Fatal(err)
	}

	declared := map[string]bool{}

	for _, source := range sources {
		text, err := os.ReadFile(source)

		if err != nil {
			t.Fatal(err)
		}

		for _, method := range golibTestMethod.FindAllStringSubmatch(string(text), -1) {
			declared[method[1]] = true
		}
	}

	if len(declared) < 1000 {
		t.Fatalf("only %d test methods read from %d sources: the pattern no longer reads them", len(declared), len(sources))
	}

	for _, pair := range expectedSkipsPairs {
		for _, rid := range pair {
			listed := expectedSkipNames(readRepoFile(t, expectedSkipsFolder+"/"+rid+".txt"))

			if len(listed) == 0 {
				t.Errorf("%s/%s.txt names no test", expectedSkipsFolder, rid)
			}

			for _, name := range unknownSkips(listed, declared) {
				t.Errorf("%s/%s.txt names %s, which no GolibTests source declares (renamed or removed?)", expectedSkipsFolder, rid, name)
			}
		}
	}

	// The fault the guard is for: a list that keeps a test's old name.
	if got := unknownSkips(expectedSkipNames("# header\nAValueKindPointeeThatHoldsAReferenceIsB2a  # off\n"), declared); len(got) != 1 {
		t.Errorf("a list with an old name passed: %v", got)
	}
}

func TestExpectedSkipsOfASystemAgree(t *testing.T) {
	for _, pair := range expectedSkipsPairs {
		x64 := expectedSkipNames(readRepoFile(t, expectedSkipsFolder+"/"+pair[0]+".txt"))
		arm64 := expectedSkipNames(readRepoFile(t, expectedSkipsFolder+"/"+pair[1]+".txt"))

		for _, name := range unpairedSkips(x64, arm64) {
			t.Errorf("%s is in only one of %s.txt and %s.txt: add it to the other, or to processorSkips when the processor decides it",
				name, pair[0], pair[1])
		}
	}

	// A new test on one list only, and a test of the processor.
	x64 := expectedSkipNames("ACapNotReachedSaysNothing  # Linux's\nABC  # both\n")
	arm64 := expectedSkipNames("ABC  # both\n?RuntimeX86HasAVXIsTrueOnAnAVXHost  # not x86\n")

	if got := strings.Join(unpairedSkips(x64, arm64), " "); got != "ACapNotReachedSaysNothing" {
		t.Errorf("planted lists: got %q", got)
	}
}
