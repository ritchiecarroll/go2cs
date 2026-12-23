// cgoTests_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

// cgo Phase 3, increment 3.4, seat 4a (docs/phase4/DESIGN-cgo-phase3-marshaling.md section 19): -cgo with -tests, for
// ONE package, into an output outside the repository's corpus. The package's production load, its test loads and the
// oracle run cgo-on; every other package stays the corpus's cgo-off build.

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The fixture calls strtod, not abs: gcc compiles abs as a builtin, so cmd/cgo's binary imports no symbol for it and the
// verified-names rule refuses it by name (read on the hosted leg 45488939174). strtod is the p3 fixture's, proven on
// linux, darwin and windows.
const cgoTestsFixture = `package cgot4

/*
#include <stdlib.h>
*/
import "C"

import "unsafe"

// cdouble is net's shape (_C_socklen_t = C.socklen_t): an alias of a C type, declared in the file that imports C and
// named from a plain file of the same package (cgot4_plain.go). csize aliases a C TYPEDEF, as socklen_t is: a base type's
// alias did not reproduce the defect (45512989670, 45515592828 passed on the old converter).
type cdouble = C.double

type csize = C.size_t

// Parse is C's strtod over a C copy of s, through the cgo route.
func Parse(s string) float64 {
	cs := C.CString(s)
	defer C.free(unsafe.Pointer(cs))

	return float64(C.strtod(cs, nil))
}
`

// cgoTestsFixturePlain converts to that alias in a file with no import "C". net's cgo_unix.go does the same
// (_C_socklen_t(syscall.SizeofSockaddrInet4)), and its emission spelled the cast C.@uint in a file with no using C:
// CS0246 at the first build of net's cgo-on test host (19.6, probe 45510185924).
const cgoTestsFixturePlain = `package cgot4

import "math"

// Half halves x through the C type, from a file that does not import C.
func Half(x float64) float64 { return float64(cdouble(x) / 2) }

// Pair returns an untyped constant of another package converted to the C type's alias, in a tuple: net's cgoSockaddr
// shape, whose cast rendered the alias's target (C.@uint) where Half's renders the alias by name (a variable's
// conversion did not reproduce the defect: run 45512989670).
func Pair() (int, csize) { return 1, csize(math.MaxInt8) }
`

const cgoTestsFixtureTest = `package cgot4

import "testing"

func TestPairThroughTheAliasConstant(t *testing.T) {
	if one, got := Pair(); one != 1 || got != 127 {
		t.Errorf("Pair() = %d, %v, want 1, 127", one, got)
	}
}

func TestHalfThroughTheAlias(t *testing.T) {
	if got := Half(3); got != 1.5 {
		t.Errorf("Half(3) = %v, want 1.5", got)
	}
}

func TestParseCrossesToC(t *testing.T) {
	if got := Parse("1.5abc"); got != 1.5 {
		t.Errorf("Parse(\"1.5abc\") = %v, want 1.5", got)
	}
}

func TestParseOfNothing(t *testing.T) {
	if got := Parse("abc"); got != 0 {
		t.Errorf("Parse(\"abc\") = %v, want 0", got)
	}
}
`

// A package whose production file calls C and whose _test.go calls that function converts with its tests, builds its
// test host and matches Go's verdicts. Before seat 4a, checkCgoFlag refused the pair ("-cgo cannot be combined with
// -tests"), so this row read red with that text.
func TestACgoPackageConvertsWithItsTestsAndMatchesGo(t *testing.T) {
	if os.Getenv(cgoBuildEnv) != "1" {
		t.Skipf("NOT RUN: set %s=1 to convert, build and compare (Inconclusive, not a pass)", cgoBuildEnv)
	}

	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Skip("NOT RUN: no dotnet on PATH (Inconclusive, not a pass)")
	}

	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	module := t.TempDir()
	writeCgoFixture(t, module, "go.mod", "module example.com/cgot4\n\ngo 1.26\n")
	writeCgoFixture(t, module, "cgot4.go", cgoTestsFixture)
	writeCgoFixture(t, module, "cgot4_plain.go", cgoTestsFixturePlain)
	writeCgoFixture(t, module, "cgot4_test.go", cgoTestsFixtureTest)

	root := seedCgoScratchRoot(t, treeSrc)
	output := filepath.Join(root, "core", "cgot4")
	args := []string{"-go2cspath", root, "-cgo", "-tests", "-test-action", "all", "-test-timeout", "10m", module, output}

	cmd := exec.Command(driverBinary(t), args...)
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=1")
	combined, err := cmd.CombinedOutput()

	if err != nil {
		t.Fatalf("go2cs -cgo -tests failed: %v\n%s", err, lastLines(string(combined), 40))
	}

	data, err := os.ReadFile(filepath.Join(output, "go2cs_test_comparison.json"))

	if err != nil {
		t.Fatalf("no comparison record: %v\n%s", err, lastLines(string(combined), 40))
	}

	var record testComparison

	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatalf("comparison record: %v", err)
	}

	t.Logf("READING: status %q matched %v go %v csharp %v errors %v", record.Status, record.Matched, record.Go, record.CSharp, record.Errors)

	for _, name := range []string{"TestParseCrossesToC", "TestParseOfNothing", "TestHalfThroughTheAlias", "TestPairThroughTheAliasConstant"} {
		if record.Go[name] != "pass" || record.CSharp[name] != "pass" {
			t.Errorf("%s: go %q, go2cs %q, want pass on both sides", name, record.Go[name], record.CSharp[name])
		}
	}

	if !record.Matched {
		t.Errorf("the comparison did not match: %s", strings.Join(record.Errors, "; "))
	}
}

const cgoSwapStub = `// The fixture's stub, selected when cgo is off.

//go:build !cgo

package cgot5

// Name names the build that selected this file.
func Name() string { return "stub" }
`

const cgoSwapCgo = `// The fixture's cgo file, selected when cgo is on.

//go:build cgo

package cgot5

/*
#include <stdlib.h>
*/
import "C"

import "unsafe"

// Name names the build that selected this file, through C.
func Name() string {
	cs := C.CString("2")
	defer C.free(unsafe.Pointer(cs))

	return "cgo" + string(rune('0'+int(C.strtod(cs, nil))))
}
`

const cgoSwapTest = `package cgot5

import "testing"

func TestNameIsTheCgoFile(t *testing.T) {
	if got := Name(); got != "cgo2" {
		t.Errorf("Name() = %q, want %q", got, "cgo2")
	}
}
`

// Seat 4c's build row (COORD's condition 4, inbox H 20261124T231602Z): an output that already holds the package's
// cgo-OFF emission, as a root seeded from the corpus does, then -cgo -tests into it. The cgo-on load swaps the stub for
// the cgo file, and both define Name. Without the removal, the test host's build fails CS0111 on Name (net's first
// build read the same class six times); with it, the stub's C# goes, the host builds, and the test matches Go.
func TestACgoTestsConversionOverACgoOffEmissionRemovesTheStub(t *testing.T) {
	if os.Getenv(cgoBuildEnv) != "1" {
		t.Skipf("NOT RUN: set %s=1 to convert, build and compare (Inconclusive, not a pass)", cgoBuildEnv)
	}

	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Skip("NOT RUN: no dotnet on PATH (Inconclusive, not a pass)")
	}

	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	module := t.TempDir()
	writeCgoFixture(t, module, "go.mod", "module example.com/cgot5\n\ngo 1.26\n")
	writeCgoFixture(t, module, "name_stub.go", cgoSwapStub)
	writeCgoFixture(t, module, "name_cgo.go", cgoSwapCgo)
	writeCgoFixture(t, module, "name_test.go", cgoSwapTest)

	root := seedCgoScratchRoot(t, treeSrc)
	output := filepath.Join(root, "core", "cgot5")
	stub := filepath.Join(output, "name_stub.cs")

	// The seed: the package's cgo-off emission, with -comments as the corpus is emitted.
	seed := exec.Command(driverBinary(t), "-go2cspath", root, "-comments", module, output)
	seed.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=0")

	if out, err := seed.CombinedOutput(); err != nil {
		t.Fatalf("the cgo-off seed conversion failed: %v\n%s", err, lastLines(string(out), 30))
	}

	if _, err := os.Stat(stub); err != nil {
		t.Fatalf("premise: the cgo-off emission holds %s: %v", stub, err)
	}

	cmd := exec.Command(driverBinary(t), "-go2cspath", root, "-cgo", "-tests", "-test-action", "all", "-test-timeout", "10m", module, output)
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=1")
	combined, err := cmd.CombinedOutput()

	for _, line := range strings.Split(string(combined), "\n") {
		if strings.HasPrefix(line, "cgo: removed ") || strings.Contains(line, "error CS") {
			t.Logf("READING: %s", strings.TrimSpace(line))
		}
	}

	if err != nil {
		t.Fatalf("go2cs -cgo -tests over the cgo-off emission failed: %v\n%s", err, lastLines(string(combined), 40))
	}

	if _, err := os.Stat(stub); err == nil {
		t.Errorf("%s is still there: the cgo-on conversion did not remove the stub it deselects", stub)
	}

	data, err := os.ReadFile(filepath.Join(output, "go2cs_test_comparison.json"))

	if err != nil {
		t.Fatalf("no comparison record: %v", err)
	}

	var record testComparison

	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatalf("comparison record: %v", err)
	}

	t.Logf("READING: status %q matched %v go %v csharp %v", record.Status, record.Matched, record.Go, record.CSharp)

	if record.Go["TestNameIsTheCgoFile"] != "pass" || record.CSharp["TestNameIsTheCgoFile"] != "pass" || !record.Matched {
		t.Errorf("want TestNameIsTheCgoFile passing on both sides, matched; got go %q, go2cs %q, matched %v", record.Go["TestNameIsTheCgoFile"], record.CSharp["TestNameIsTheCgoFile"], record.Matched)
	}
}

// seedCgoScratchRoot is a -cgo -tests scratch root's seed step, as the hosted leg runs it: a copy of this checkout's
// src/core and src/gen, the two props files beside them, go2cs-gen's one input outside gen (the converter's
// field-collision list), and the marker checkCgoTestsOutput asks for. Build output is not copied. It returns the root
// (the -go2cspath directory).
func seedCgoScratchRoot(t *testing.T, treeSrc string) string {
	t.Helper()

	root := filepath.Join(t.TempDir(), "src")

	copyTree := func(from, to string) {
		err := filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			relative, _ := filepath.Rel(from, path)
			target := filepath.Join(to, relative)

			if entry.IsDir() {
				switch entry.Name() {
				case "bin", "obj", "Generated", ".vs":
					return filepath.SkipDir
				}

				return os.MkdirAll(target, 0o755)
			}

			data, err := os.ReadFile(path)

			if err != nil {
				return err
			}

			return os.WriteFile(target, data, 0o644)
		})

		if err != nil {
			t.Fatalf("seed %s: %v", from, err)
		}
	}

	copyTree(filepath.Join(treeSrc, "core"), filepath.Join(root, "core"))
	copyTree(filepath.Join(treeSrc, "gen"), filepath.Join(root, "gen"))

	for _, file := range []string{"Directory.Build.props", "version.props", filepath.Join("go2cs", "fieldAccessCollisions.txt")} {
		data, err := os.ReadFile(filepath.Join(treeSrc, file))

		if err != nil {
			t.Fatalf("seed %s: %v", file, err)
		}

		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, file)), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(root, file), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.WriteFile(filepath.Join(root, cgoScratchRootMarker), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	return root
}

// cgoTestsWithHost converts a cgo fixture module with -cgo -tests -test-action all into a seeded scratch root, logs every
// C# error line the run prints, and returns its comparison record. It fails the test when the run or the record fails.
func cgoTestsWithHost(t *testing.T, pkg string, files map[string]string) testComparison {
	t.Helper()

	if os.Getenv(cgoBuildEnv) != "1" {
		t.Skipf("NOT RUN: set %s=1 to convert, build and compare (Inconclusive, not a pass)", cgoBuildEnv)
	}

	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Skip("NOT RUN: no dotnet on PATH (Inconclusive, not a pass)")
	}

	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	module := t.TempDir()
	writeCgoFixture(t, module, "go.mod", "module example.com/"+pkg+"\n\ngo 1.26\n")

	for name, contents := range files {
		writeCgoFixture(t, module, name, contents)
	}

	root := seedCgoScratchRoot(t, treeSrc)
	output := filepath.Join(root, "core", pkg)

	cmd := exec.Command(driverBinary(t), "-go2cspath", root, "-cgo", "-tests", "-test-action", "all", "-test-timeout", "10m", module, output)
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=1")
	combined, err := cmd.CombinedOutput()

	// Each C# error is logged with the converted line it names, which the run's own output does not show.
	located := regexp.MustCompile(`([^\s:]+\.cs)\((\d+),\d+\): error CS`)
	logged := map[string]bool{}

	for _, line := range strings.Split(string(combined), "\n") {
		if !strings.Contains(line, "error CS") && !strings.Contains(line, "warning CS0436") {
			continue
		}

		t.Logf("READING: %s", strings.TrimSpace(line))

		if match := located.FindStringSubmatch(line); match != nil && !logged[match[1]+":"+match[2]] {
			logged[match[1]+":"+match[2]] = true

			if source, readErr := os.ReadFile(match[1]); readErr == nil {
				lines := strings.Split(strings.ReplaceAll(string(source), "\r\n", "\n"), "\n")

				if number, _ := strconv.Atoi(match[2]); number >= 1 && number <= len(lines) {
					t.Logf("READING: %s:%d is %s", filepath.Base(match[1]), number, strings.TrimSpace(lines[number-1]))
				}
			}
		}
	}

	if err != nil {
		t.Fatalf("go2cs -cgo -tests failed: %v\n%s", err, lastLines(string(combined), 40))
	}

	data, err := os.ReadFile(filepath.Join(output, "go2cs_test_comparison.json"))

	if err != nil {
		t.Fatalf("no comparison record: %v\n%s", err, lastLines(string(combined), 40))
	}

	var record testComparison

	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatalf("comparison record: %v", err)
	}

	t.Logf("READING: status %q matched %v go %v csharp %v errors %v", record.Status, record.Matched, record.Go, record.CSharp, record.Errors)

	return record
}

// cgoTestsWantPass asserts each named test passes on both sides and the comparison matched.
func cgoTestsWantPass(t *testing.T, record testComparison, names ...string) {
	t.Helper()

	for _, name := range names {
		if record.Go[name] != "pass" || record.CSharp[name] != "pass" {
			t.Errorf("%s: go %q, go2cs %q, want pass on both sides", name, record.Go[name], record.CSharp[name])
		}
	}

	if !record.Matched {
		t.Errorf("the comparison did not match: %s", strings.Join(record.Errors, "; "))
	}
}

const cgoHostCType = `package cgot6

/*
struct go2cs_t6pt { int v; };
*/
import "C"

// point is a C struct the package's tests name, as go-sqlite3's do through SQLiteStmt's *C.sqlite3_stmt.
type point = C.struct_go2cs_t6pt

// Set stores v in p's C field.
func Set(p *point, v int) { p.v = C.int(v) }

// Get reads p's C field.
func Get(p *point) int { return int(p.v) }
`

const cgoHostCTypeTest = `package cgot6

import "testing"

func TestTheTestsNameTheCStruct(t *testing.T) {
	var p point
	Set(&p, 3)

	if got := Get(&p); got != 3 || p.v != 3 {
		t.Errorf("Get(&p) = %d, p.v = %d, want 3", got, p.v)
	}
}
`

// Wall 2 of go-sqlite3's test host (COORD 20261129T192219Z, train 22): a package with internal tests takes the white-box
// reference model, so its test assembly references production's. package_test_info.cs carried a stamped declaration of
// the C pseudo-package class all the same: a second, empty cgot6ꓸC_package in the tests assembly, which shadows the
// referenced one (CS0436) and hides its members, so a test naming the C struct fails CS0426 (go-sqlite3's
// sqlite3ꓸC_package.struct_sqlite3_stmt, union probe run 46248009958).
func TestACgoTestHostReachesProductionsCPseudoPackage(t *testing.T) {
	record := cgoTestsWithHost(t, "cgot6", map[string]string{"cgot6.go": cgoHostCType, "cgot6_test.go": cgoHostCTypeTest})
	cgoTestsWantPass(t, record, "TestTheTestsNameTheCStruct")
}

const cgoHostBenchmarksTest = `package cgot4

import "testing"

// benchmarks is go-sqlite3's shape (sqlite3_test.go: a table of {Name, F} that a benchmark runs through b.Run).
var benchmarks = []testing.InternalBenchmark{
	{Name: "Half", F: func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			Half(3)
		}
	}},
}

func TestTheBenchmarkTableIsNamed(t *testing.T) {
	if len(benchmarks) != 1 || benchmarks[0].Name != "Half" || benchmarks[0].F == nil {
		t.Errorf("benchmarks = %v, want one entry named Half", len(benchmarks))
	}
}
`

// Wall 1 of go-sqlite3's test host (COORD 20261129T192219Z, train 22): a test that declares a []testing.InternalBenchmark
// table fails its host's build CS0426, because the hand-owned testing package declares InternalTest and not
// InternalBenchmark (union probe run 46246119993).
func TestACgoTestHostCompilesAnInternalBenchmarkTable(t *testing.T) {
	record := cgoTestsWithHost(t, "cgot4", map[string]string{
		"cgot4.go":            cgoTestsFixture,
		"cgot4_plain.go":      cgoTestsFixturePlain,
		"cgot4_bench_test.go": cgoHostBenchmarksTest,
	})
	cgoTestsWantPass(t, record, "TestTheBenchmarkTableIsNamed")
}

const cgoHostTestTableTest = `package cgot4

import "testing"

// suite is go-sqlite3's shape (sqlite3_test.go: a table of {Name, F} that its TestSuite runs through t.Run).
var suite = []testing.InternalTest{
	{Name: "TestHalfOfFour", F: testHalfOfFour},
	{Name: "TestHalfOfSix", F: testHalfOfSix},
}

func testHalfOfFour(t *testing.T) {
	if got := Half(4); got != 2 {
		t.Errorf("Half(4) = %v, want 2", got)
	}
}

func testHalfOfSix(t *testing.T) {
	if got := Half(6); got != 3 {
		t.Errorf("Half(6) = %v, want 3", got)
	}
}

func TestSuite(t *testing.T) {
	for _, test := range suite {
		t.Run(test.Name, test.F)
	}
}
`

// go-sqlite3's TestSuite and the eight tests under it: the host runs a table of testing.InternalTest that a test reads
// for itself, and every test in the table passes on both sides under the name that the table gives it.
func TestACgoTestHostRunsAnInternalTestTable(t *testing.T) {
	record := cgoTestsWithHost(t, "cgot4", map[string]string{
		"cgot4.go":            cgoTestsFixture,
		"cgot4_plain.go":      cgoTestsFixturePlain,
		"cgot4_suite_test.go": cgoHostTestTableTest,
	})
	cgoTestsWantPass(t, record, "TestSuite", "TestSuite/TestHalfOfFour", "TestSuite/TestHalfOfSix")
}
