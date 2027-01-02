// moduleTestsDriver_integration_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
)

// The -tests -recurse driver, driven through the REAL command line: the converter is built from this
// tree once, then run over a hermetic three-package module shaped like golang-jwt/jwt -- a root package,
// a sub-package with an external test, and a test helper imported ONLY from _test.go files.

var (
	driverBinaryOnce sync.Once
	driverBinaryPath string
	driverBinaryErr  error
)

func driverBinary(t *testing.T) string {
	t.Helper()

	driverBinaryOnce.Do(func() {
		dir, err := os.MkdirTemp("", "go2cs-m3-driver")

		if err != nil {
			driverBinaryErr = err
			return
		}

		driverBinaryPath = filepath.Join(dir, "go2cs")

		if runtime.GOOS == "windows" {
			driverBinaryPath += ".exe"
		}

		build := exec.Command("go", "build", "-o", driverBinaryPath, ".")

		if output, buildErr := build.CombinedOutput(); buildErr != nil {
			driverBinaryErr = buildErr
			driverBinaryPath = string(output)
		}
	})

	if driverBinaryErr != nil {
		t.Fatalf("building the converter: %v\n%s", driverBinaryErr, driverBinaryPath)
	}

	return driverBinaryPath
}

// writeJwtLikeModule writes the fixture module with the given `go` line and returns its directory.
func writeJwtLikeModule(t *testing.T, root string, goLine string) string {
	t.Helper()

	moduleDir := filepath.Join(root, "jwtlike")
	depDir := filepath.Join(root, "dep")

	// A third-party dependency (a local replace) WITH its own tests: converted, because production
	// imports it, but never given a test project -- phase B runs over main-module packages only.
	writeModuleFile(t, filepath.Join(depDir, "go.mod"), "module example.test/dep\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(depDir, "prefix.go"), "package dep\n\nfunc Prefix() string {\n\treturn \"signed:\"\n}\n")
	writeModuleFile(t, filepath.Join(depDir, "prefix_test.go"),
		"package dep\n\nimport \"testing\"\n\nfunc TestPrefix(t *testing.T) {\n\tif Prefix() == \"\" {\n\t\tt.Fatal(\"empty\")\n\t}\n}\n")

	// A test-only DEPENDENCY: a separate module imported only from a _test.go file. The production load
	// (`./...` over the module) never reaches it -- unlike the in-module helper testutil below, which
	// `./...` matches -- so only the driver's test-closure discovery converts it.
	testkitDir := filepath.Join(root, "testkit")
	writeModuleFile(t, filepath.Join(testkitDir, "go.mod"), "module example.test/testkit\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(testkitDir, "same.go"),
		"package testkit\n\nfunc Same(a, b string) bool {\n\treturn a == b\n}\n")

	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"),
		"module example.test/jwtlike\n\ngo "+goLine+"\n\nrequire (\n\texample.test/dep v0.0.0\n\texample.test/testkit v0.0.0\n)\n\n"+
			"replace example.test/dep => ../dep\n\nreplace example.test/testkit => ../testkit\n")
	writeModuleFile(t, filepath.Join(moduleDir, "token.go"),
		"package jwtlike\n\nimport \"example.test/dep\"\n\nfunc Sign(claim string) string {\n\treturn dep.Prefix() + claim\n}\n")
	writeModuleFile(t, filepath.Join(moduleDir, "token_test.go"),
		"package jwtlike\n\nimport (\n\t\"testing\"\n\n\t\"example.test/jwtlike/testutil\"\n)\n\n"+
			"func TestSign(t *testing.T) {\n\ttestutil.Expect(t, Sign(\"a\"), \"signed:a\")\n}\n")
	writeModuleFile(t, filepath.Join(moduleDir, "request", "request.go"),
		"package request\n\nimport \"example.test/jwtlike\"\n\nfunc FromHeader(h string) string {\n\treturn jwtlike.Sign(h)\n}\n")
	writeModuleFile(t, filepath.Join(moduleDir, "request", "request_test.go"),
		"package request_test\n\nimport (\n\t\"testing\"\n\n\t\"example.test/jwtlike\"\n\t\"example.test/jwtlike/request\"\n\t\"example.test/jwtlike/testutil\"\n\t\"example.test/testkit\"\n)\n\n"+
			"func TestFromHeader(t *testing.T) {\n\ttestutil.Expect(t, request.FromHeader(\"h\"), jwtlike.Sign(\"h\"))\n\tif !testkit.Same(\"x\", \"x\") {\n\t\tt.Fatal(\"testkit\")\n\t}\n}\n")
	writeModuleFile(t, filepath.Join(moduleDir, "testutil", "expect.go"),
		"package testutil\n\nimport \"testing\"\n\nfunc Expect(t *testing.T, got, want string) {\n\tt.Helper()\n\tif got != want {\n\t\tt.Fatalf(\"got %q, want %q\", got, want)\n\t}\n}\n")

	return moduleDir
}

func runTestsRecurse(t *testing.T, moduleDir string, outRoot string) (string, error) {
	t.Helper()

	return runTestsRecurseAction(t, "convert", moduleDir, outRoot)
}

// runTestsRecurseAction runs -tests -recurse with -test-action action over moduleDir, against this tree's src.
func runTestsRecurseAction(t *testing.T, action string, moduleDir string, outRoot string, flags ...string) (string, error) {
	t.Helper()

	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	arguments := append([]string{"-tests", "-test-action", action, "-recurse", "-go2cspath", treeSrc}, flags...)
	cmd := exec.Command(driverBinary(t), append(arguments, moduleDir, outRoot)...)
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=")
	output, err := cmd.CombinedOutput()

	return string(output), err
}

var absolutePathPattern = regexp.MustCompile(`Include="(?:[A-Za-z]:[\\/]|/)`)

// TestTestsRecurseConvertsAModuleAgainstItsTests is arms (a)-(c): the command line accepts -tests
// -recurse; the test-only helper is converted; and every test project references its siblings
// RELATIVELY -- no emitted csproj carries a machine path.
func TestTestsRecurseConvertsAModuleAgainstItsTests(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a module with its tests")
	}

	root := t.TempDir()
	moduleDir := writeJwtLikeModule(t, root, "1.23")
	outRoot := filepath.Join(root, "out")

	// (a) The combination is accepted.
	output, err := runTestsRecurse(t, moduleDir, outRoot)

	if err != nil {
		t.Fatalf("go2cs -tests -recurse failed: %v\n%s", err, output)
	}

	srcRoot := filepath.Join(outRoot, "src", "example.test", "jwtlike")

	// (c) The test-only DEPENDENCY -- a module imported only from a _test.go file, which the production
	// closure never reaches -- is converted into pkg/, and the in-module helper beside its siblings.
	testkitDir := filepath.Join(outRoot, "pkg", "example.test", "testkit")

	if cs, _ := filepath.Glob(filepath.Join(testkitDir, "*.cs")); len(cs) == 0 {
		t.Errorf("the test-only dependency example.test/testkit was not converted (no .cs under %s)", testkitDir)
	}

	if cs, _ := filepath.Glob(filepath.Join(srcRoot, "testutil", "*.cs")); len(cs) == 0 {
		t.Errorf("the in-module helper example.test/jwtlike/testutil was not converted (no .cs under %s)", filepath.Join(srcRoot, "testutil"))
	}

	// Both packages with tests got a test project in their own phase-A directory.
	var testProjects []string

	for _, dir := range []string{srcRoot, filepath.Join(srcRoot, "request")} {
		projects, _ := filepath.Glob(filepath.Join(dir, "*.tests.csproj"))

		if len(projects) != 1 {
			t.Fatalf("want one test project in %s, got %v\n%s", dir, projects, output)
		}

		testProjects = append(testProjects, projects[0])
	}

	// Nothing EXTRA was converted: the go command's synthesized test mains (`p.test`) are scaffolding,
	// and a directory for one means phase A converted it -- and phase B then took it for a package.
	// (Keyed on the exact paths a test main would take: the fixture's own domain directory
	// `example.test` also ends in `.test`, so a suffix match would fire on it.)
	for _, testMain := range []string{srcRoot + ".test", filepath.Join(srcRoot, "request.test")} {
		if _, statErr := os.Stat(testMain); statErr == nil {
			t.Errorf("a synthesized test main was converted: %s", testMain)
		}
	}

	// Phase B ran over MAIN-MODULE packages only: the third-party dependency is converted (production
	// imports it) but has no test project, although it has tests of its own.
	depDir := filepath.Join(outRoot, "pkg", "example.test", "dep")

	if cs, _ := filepath.Glob(filepath.Join(depDir, "*.cs")); len(cs) == 0 {
		t.Errorf("the third-party dependency example.test/dep was not converted into %s", depDir)
	}

	if tests, _ := filepath.Glob(filepath.Join(depDir, "*.tests.csproj")); len(tests) != 0 {
		t.Errorf("phase B converted a THIRD-PARTY package's tests: %v", tests)
	}

	// (b) No machine path in any emitted project, test or production.
	err = filepath.WalkDir(outRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || !strings.HasSuffix(path, ".csproj") {
			return walkErr
		}

		data, readErr := os.ReadFile(path)

		if readErr != nil {
			return readErr
		}

		if match := absolutePathPattern.Find(data); match != nil {
			t.Errorf("%s carries an ABSOLUTE reference (%s...):\n%s", path, match, data)
		}

		return nil
	})

	if err != nil {
		t.Fatal(err)
	}

	// Each test project reaches what its tests import -- the root package, the helper -- through the
	// recurse layout, relatively.
	expected := map[string][]string{
		testProjects[0]: {"testutil/example.test.jwtlike.testutil.csproj"},
		testProjects[1]: {"../example.test.jwtlike.csproj", "../testutil/example.test.jwtlike.testutil.csproj",
			"../../../../pkg/example.test/testkit/example.test.testkit.csproj"},
	}

	for project, wants := range expected {
		contents := readGenerated(t, project)

		for _, want := range wants {
			if !strings.Contains(contents, `Include="`+want+`"`) {
				t.Errorf("%s does not reference %s relatively:\n%s", project, want, contents)
			}
		}
	}
}

// TestTestsRecurseRefusesANewerGoLineAndAnInModuleRoot is arms (d) and (e): a module whose go line is
// newer than the corpus release is refused naming both, and so is an output root inside the module.
func TestTestsRecurseRefusesANewerGoLineAndAnInModuleRoot(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter")
	}

	root := t.TempDir()
	newer := writeJwtLikeModule(t, filepath.Join(root, "newer"), "1.99")

	output, err := runTestsRecurse(t, newer, filepath.Join(root, "newer-out"))

	if err == nil || !strings.Contains(output, "go 1.99") || !strings.Contains(output, "GoStdLibVersion") {
		t.Errorf("a `go 1.99` module was not refused naming its go line and the corpus release (err=%v):\n%s", err, output)
	}

	current := writeJwtLikeModule(t, filepath.Join(root, "current"), "1.23")

	output, err = runTestsRecurse(t, current, filepath.Join(current, "out"))

	if err == nil || !strings.Contains(output, "inside the module's source tree") {
		t.Errorf("an output root inside the module was not refused (err=%v):\n%s", err, output)
	}
}

// writeRefusedPackageModule writes a module whose packages relate to one refused package (recurseRefusalFixture's
// GO2CS2002 shape) in each way a tested package can:
//   - good: tested, and neither it nor its tests reach refused/;
//   - refused: tested, and refused itself;
//   - blocked: tested, and its production code imports refused/;
//   - viatest: tested, and only its _test.go imports refused/.
func writeRefusedPackageModule(t *testing.T, root string) string {
	t.Helper()

	moduleDir := filepath.Join(root, "skipmod")
	testFile := func(pkg, call string) string {
		return "package " + pkg + "\n\nimport \"testing\"\n\nfunc TestIt(t *testing.T) {\n\t" + call + "\n}\n"
	}

	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/skipmod\n\ngo 1.26\n")
	writeModuleFile(t, filepath.Join(moduleDir, "good", "good.go"), "package good\n\nfunc One() int { return 1 }\n")
	writeModuleFile(t, filepath.Join(moduleDir, "good", "good_test.go"), testFile("good", "if One() != 1 {\n\t\tt.Fatal(\"one\")\n\t}"))
	writeModuleFile(t, filepath.Join(moduleDir, "refused", "refused.go"), recurseRefusalFixture["refused/refused.go"])
	writeModuleFile(t, filepath.Join(moduleDir, "refused", "refused_test.go"), testFile("refused", "Run()"))
	writeModuleFile(t, filepath.Join(moduleDir, "blocked", "blocked.go"),
		"package blocked\n\nimport \"example.test/skipmod/refused\"\n\nfunc Use() { refused.Run() }\n")
	writeModuleFile(t, filepath.Join(moduleDir, "blocked", "blocked_test.go"), testFile("blocked", "Use()"))
	writeModuleFile(t, filepath.Join(moduleDir, "viatest", "viatest.go"), "package viatest\n\nfunc Two() int { return 2 }\n")
	writeModuleFile(t, filepath.Join(moduleDir, "viatest", "viatest_test.go"),
		"package viatest\n\nimport (\n\t\"testing\"\n\n\t\"example.test/skipmod/refused\"\n)\n\nfunc TestIt(t *testing.T) {\n\trefused.Run()\n\t_ = Two()\n}\n")

	return moduleDir
}

// TestTestsRecurseConvertsWhatItCanPastARefusedPackage: under -tests -recurse a refused package does not end the run.
// As `go test ./...` does, each tested package gets its own verdict: one whose test closure does not reach the refused
// package is converted and tested, and one that is refused or whose test closure imports a refused package is
// reported by name without a test project. The run still exits nonzero, as `go test ./...` does when a package
// fails to build, naming the refused package.
func TestTestsRecurseConvertsWhatItCanPastARefusedPackage(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a module with its tests")
	}

	root := t.TempDir()
	moduleDir := writeRefusedPackageModule(t, root)
	outRoot := filepath.Join(root, "out")

	output, err := runTestsRecurse(t, moduleDir, outRoot)

	if err == nil {
		t.Errorf("exit 0; want nonzero, since a package was refused\n%s", output)
	}

	srcRoot := filepath.Join(outRoot, "src", "example.test", "skipmod")
	testProjects := func(pkg string) []string {
		projects, _ := filepath.Glob(filepath.Join(srcRoot, pkg, "*.tests.csproj"))
		return projects
	}

	// good/ is outside the refused package's reach: phase B converts its tests.
	if projects := testProjects("good"); len(projects) != 1 {
		t.Errorf("good/: want one test project, got %v; a refused package outside its test closure must not stop it\n%s", projects, output)
	}

	// refused/ gets no project at all, and the others no test project.
	if hasProject(t, filepath.Join(srcRoot, "refused")) {
		t.Errorf("refused/ has a project; want none, since it was refused")
	}

	for _, pkg := range []string{"refused", "blocked", "viatest"} {
		if projects := testProjects(pkg); len(projects) != 0 {
			t.Errorf("%s/: want no test project, got %v", pkg, projects)
		}
	}

	// blocked/ and viatest/ still convert as production code, as under plain -recurse.
	for _, pkg := range []string{"blocked", "viatest"} {
		if !hasProject(t, filepath.Join(srcRoot, pkg)) {
			t.Errorf("%s/: no production project; want it converted, as plain -recurse converts it", pkg)
		}
	}

	checkRefusedPackageReasons(t, output)
}

// checkRefusedPackageReasons checks a -tests -recurse run over writeRefusedPackageModule's module names the refused
// package, and each tested package it reaches with the reason, and does not name good/.
func checkRefusedPackageReasons(t *testing.T, output string) {
	t.Helper()

	for _, want := range []string{
		"Refused 1 package (no project written):",
		"  example.test/skipmod/refused  GO2CS2002",
		"-tests example.test/skipmod/refused: not converted: the package was refused (GO2CS2002)",
		"-tests example.test/skipmod/blocked: not converted: its test closure imports the refused package example.test/skipmod/refused",
		"-tests example.test/skipmod/viatest: not converted: its test closure imports the refused package example.test/skipmod/refused",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("output does not contain %q\n%s", want, output)
		}
	}

	if strings.Contains(output, "-tests example.test/skipmod/good: not converted") {
		t.Errorf("good/ is reported as not converted; its test closure does not reach refused/\n%s", output)
	}
}

// testsE2EEnv turns on the -tests -recurse arms that build and run a converted test project. It is opt-in, since the
// build takes the fixture's whole closure of the converted standard library, which takes minutes. The hosted
// cgo-e2e stage sets it (os-matrix.yml) because that stage's 60-minute test budget fits the cold build; this is not a
// cgo test.
const testsE2EEnv = "GO2CS_TESTS_E2E"

// TestTestsRecurseRunsWhatItCanPastARefusedPackage is TestTestsRecurseConvertsWhatItCanPastARefusedPackage run with
// -test-action all: good/'s converted tests build, run and compare equal to go test, while the refused package and
// the two packages it reaches are named and not built.
func TestTestsRecurseRunsWhatItCanPastARefusedPackage(t *testing.T) {
	if os.Getenv(testsE2EEnv) != "1" {
		t.Skipf("opt-in (%s=1): builds and runs the converted tests against the converted standard library", testsE2EEnv)
	}

	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Fatalf("%s=1 needs the .NET SDK on PATH: %v", testsE2EEnv, err)
	}

	root := t.TempDir()
	moduleDir := writeRefusedPackageModule(t, root)

	output, err := runTestsRecurseAction(t, "all", moduleDir, filepath.Join(root, "out"))

	if err == nil {
		t.Errorf("exit 0; want nonzero, since a package was refused\n%s", output)
	}

	checkRefusedPackageReasons(t, output)

	if !strings.Contains(output, "Validated 1 tests against go test") {
		t.Errorf("good/'s one test was not validated against go test\n%s", output)
	}

	if !strings.Contains(output, "phase B: 3 of 4 package(s) failed:") {
		t.Errorf("phase B does not report exactly the three packages the refusal reaches as failed\n%s", output)
	}
}

// -tests -recurse over a module-cache release that ships NO go.mod (github.com/pmezard/go-difflib v1.0.0 and
// github.com/davecgh/go-spew v1.1.1 are two, both in testify's closure). The driver used to serve the cache's
// synthesized go.mod through a `go build -overlay` in GOFLAGS, but go list and go build refuse any overlay of a file
// beneath GOMODCACHE ("Files beneath GOMODCACHE ... must not be replaced"), so phase A failed before converting
// anything. The release converts and tests as plain -recurse converts it: from a copy carrying the synthesized go.mod.
// Run against an offline fabricated cache, under a private TMPDIR.
func TestTestsRecurseConvertsAModuleCacheReleaseWithNoGoMod(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a module with its tests")
	}

	cache, moduleDir := moduleCacheFixture(t)
	writeModuleFile(t, filepath.Join(moduleDir, "old.go"), "package old\n\n// One is one.\nfunc One() int { return 1 }\n")
	writeModuleFile(t, filepath.Join(moduleDir, "old_test.go"),
		"package old\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {\n\tif One() != 1 {\n\t\tt.Fatal(\"One\")\n\t}\n}\n")

	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	tmp := t.TempDir()
	outRoot := filepath.Join(t.TempDir(), "out")
	cmd := exec.Command(driverBinary(t), "-tests", "-test-action", "convert", "-recurse", "-go2cspath", treeSrc, moduleDir, outRoot)
	cmd.Env = append(os.Environ(), "GOMODCACHE="+cache, "GOFLAGS=", "GOPROXY=off", "GOWORK=off", "GOTOOLCHAIN=local", "GONOSUMDB=*",
		"TMPDIR="+tmp, "TMP="+tmp, "TEMP="+tmp)
	combined, err := cmd.CombinedOutput()
	output := string(combined)

	if strings.Contains(output, "must not be replaced") {
		t.Fatalf("the run overlaid a file beneath GOMODCACHE, which go refuses:\n%s", lastLines(output, 12))
	}

	if err != nil {
		t.Fatalf("go2cs -tests -recurse failed on a module-cache release with no go.mod: %v\n%s", err, lastLines(output, 12))
	}

	if projects, _ := filepath.Glob(filepath.Join(outRoot, "src", "example.com", "Old", "*.tests.csproj")); len(projects) != 1 {
		t.Errorf("want one test project for example.com/Old, got %v\n%s", projects, lastLines(output, 12))
	}

	if _, statErr := os.Stat(filepath.Join(moduleDir, "go.mod")); !os.IsNotExist(statErr) {
		t.Error("a go.mod was written into the module cache")
	}

	if copies, _ := filepath.Glob(filepath.Join(tmp, "go2cs-modcopy-*")); len(copies) != 0 {
		t.Errorf("the run left its copy behind: %v", copies)
	}

	// The copy is gone when the user reads anything the run wrote, so nothing names it (COORD's ruling on the design):
	// not a file of the output root -- the converted .cs files' GoPositionMap and provenance strings included, where
	// INC 4's leak was found -- and not a line of the run's output, except the one line that announces the copy.
	const copyMarker = "go2cs-modcopy-"

	for _, line := range strings.Split(output, "\n") {
		if strings.Contains(line, copyMarker) && !strings.Contains(line, "converting a copy carrying the module cache's") {
			t.Errorf("a line of the run's output names the copy: %s", line)
		}
	}

	identities := 0

	_ = filepath.WalkDir(outRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}

		data, readErr := os.ReadFile(path)

		if readErr != nil {
			return readErr
		}

		if strings.Contains(string(data), copyMarker) {
			t.Errorf("%s names the copy", path)
		}

		// The release's own Go file identities: the source's, and the test file's in the test project.
		identities += strings.Count(string(data), `"example.com/Old@v0.9.1/`)

		return nil
	})

	if identities == 0 {
		t.Errorf("no emitted file records a Go source identity under example.com/Old@v0.9.1/\n%s", lastLines(output, 12))
	}
}

// The test-closure discovery load reads the module with the run's build tags, as the production load and each test
// conversion do. It used to load with none, so a helper package imported only from a test file under a -tags tag was
// never discovered: the test file converted (its own load has the tags) and referenced a package that was not
// converted, refused or named (github.com/davecgh/go-spew v1.1.1's dumpcgo_test.go under -tags testcgo, whose cgo
// helper spew/testdata the run must refuse by name).
func TestTestsRecurseDiscoversATaggedTestFilesImports(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a module with its tests")
	}

	root := t.TempDir()
	moduleDir := filepath.Join(root, "tagged")
	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/tagged\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(moduleDir, "one.go"), "package tagged\n\nfunc One() int { return 1 }\n")
	writeModuleFile(t, filepath.Join(moduleDir, "one_test.go"),
		"package tagged\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {\n\tif One() != 1 {\n\t\tt.Fatal(\"One\")\n\t}\n}\n")
	writeModuleFile(t, filepath.Join(moduleDir, "extra_test.go"),
		"//go:build extra\n\npackage tagged\n\nimport (\n\t\"testing\"\n\n\t\"example.test/tagged/testdata\"\n)\n\n"+
			"func TestExtra(t *testing.T) {\n\tif testdata.Two() != 2 {\n\t\tt.Fatal(\"Two\")\n\t}\n}\n")
	writeModuleFile(t, filepath.Join(moduleDir, "testdata", "two.go"), "package testdata\n\nfunc Two() int { return 2 }\n")

	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	outRoot := filepath.Join(root, "out")
	cmd := exec.Command(driverBinary(t), "-tests", "-test-action", "convert", "-recurse", "-tags", "purego,safe,noasm,extra",
		"-go2cspath", treeSrc, moduleDir, outRoot)
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=")
	combined, err := cmd.CombinedOutput()
	output := string(combined)

	if err != nil {
		t.Fatalf("go2cs -tests -recurse -tags ...,extra failed: %v\n%s", err, lastLines(output, 12))
	}

	srcRoot := filepath.Join(outRoot, "src", "example.test", "tagged")

	if cs, _ := filepath.Glob(filepath.Join(srcRoot, "extra_test.cs")); len(cs) != 1 {
		t.Fatalf("the tagged test file was not converted (want extra_test.cs under %s)\n%s", srcRoot, lastLines(output, 12))
	}

	if cs, _ := filepath.Glob(filepath.Join(srcRoot, "testdata", "*.cs")); len(cs) == 0 {
		t.Errorf("example.test/tagged/testdata, imported only by the tagged test file, was not converted\n%s", lastLines(output, 12))
	}
}

// runTestsRecurseFrom is runTestsRecurseAction with the converter's working directory set to dir.
func runTestsRecurseFrom(t *testing.T, dir string, moduleDir string, outRoot string) (string, error) {
	t.Helper()

	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(driverBinary(t), "-tests", "-test-action", "convert", "-recurse", "-go2cspath", treeSrc, moduleDir, outRoot)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=")
	output, err := cmd.CombinedOutput()

	return string(output), err
}

// TestTestsRecurseResolvesEveryTestVariantsDependencies (D1a): a test project references the closure of all three
// packages -- production, internal test, external test -- but its references were resolved through an import map
// holding the LAST converted variant's closure alone. Here a's internal test imports b and its external test imports
// nothing, so b missed the map: run from outside the module the resolution fell through to go/build there and failed
// the whole run ("resolve test project dependency"), and b and c were never tested; run from inside the module it
// resolved b to its SOURCE directory and referenced a project that does not exist. Both now reference the converted b.
func TestTestsRecurseResolvesEveryTestVariantsDependencies(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a module with its tests")
	}

	root := t.TempDir()
	moduleDir := filepath.Join(root, "vartests")
	pkgFile := func(pkg, body string) string { return "package " + pkg + "\n\n" + body + "\n" }

	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/vartests\n\ngo 1.22\n")
	writeModuleFile(t, filepath.Join(moduleDir, "a", "a.go"), pkgFile("a", "func A() int { return 1 }"))
	writeModuleFile(t, filepath.Join(moduleDir, "a", "in_test.go"),
		pkgFile("a", "import (\n\t\"testing\"\n\n\t\"example.test/vartests/b\"\n)\n\nfunc TestIn(t *testing.T) { _ = b.B() }"))
	writeModuleFile(t, filepath.Join(moduleDir, "a", "ex_test.go"), pkgFile("a_test", "import \"testing\"\n\nfunc TestEx(t *testing.T) {}"))
	writeModuleFile(t, filepath.Join(moduleDir, "b", "b.go"), pkgFile("b", "func B() int { return 2 }"))
	writeModuleFile(t, filepath.Join(moduleDir, "b", "b_test.go"), pkgFile("b", "import \"testing\"\n\nfunc TestB(t *testing.T) {}"))
	writeModuleFile(t, filepath.Join(moduleDir, "c", "c.go"), pkgFile("c", "func C() int { return 3 }"))
	writeModuleFile(t, filepath.Join(moduleDir, "c", "c_test.go"), pkgFile("c", "import \"testing\"\n\nfunc TestC(t *testing.T) {}"))

	outside := filepath.Join(root, "elsewhere")

	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, run := range []struct{ name, dir string }{{"outside the module", outside}, {"inside the module", moduleDir}} {
		outRoot := filepath.Join(root, "out-"+strings.ReplaceAll(run.name, " ", "-"))
		output, err := runTestsRecurseFrom(t, run.dir, moduleDir, outRoot)

		if err != nil {
			t.Errorf("%s: %v; want exit 0\n%s", run.name, err, lastLines(output, 12))
			continue
		}

		srcRoot := filepath.Join(outRoot, "src", "example.test", "vartests")

		for _, pkg := range []string{"a", "b", "c"} {
			if projects, _ := filepath.Glob(filepath.Join(srcRoot, pkg, "*.tests.csproj")); len(projects) != 1 {
				t.Errorf("%s: %s/ has test projects %v; want one", run.name, pkg, projects)
			}

			if want := "-tests example.test/vartests/" + pkg + ": converted"; !strings.Contains(output, want) {
				t.Errorf("%s: output does not contain %q\n%s", run.name, want, lastLines(output, 12))
			}
		}

		testProject, err := os.ReadFile(filepath.Join(srcRoot, "a", "example.test.vartests.a.tests.csproj"))

		if err != nil {
			t.Errorf("%s: %v", run.name, err)
			continue
		}

		if want := `<ProjectReference Include="../b/example.test.vartests.b.csproj" />`; !strings.Contains(string(testProject), want) {
			t.Errorf("%s: a's test project does not reference the converted b (%s)", run.name, want)
		}
	}
}

// TestTestsRecurseRecordsAPackageFailureAndGoesOn (D1b, D2): a package whose test conversion fails sits before a healthy
// one. Phase B used to end the process on it (log.Fatalf), so the healthy package was never tested and nothing named
// either outcome. Now the failure is recorded with its outcome line, the next package converts and says so, and the run
// still exits nonzero naming the failed package in the phase-B summary.
func TestTestsRecurseRecordsAPackageFailureAndGoesOn(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a module with its tests")
	}

	root := t.TempDir()
	moduleDir := filepath.Join(root, "failgo")

	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/failgo\n\ngo 1.22\n")
	writeModuleFile(t, filepath.Join(moduleDir, "aa", "aa.go"), "package aa\n\nfunc A() int { return 1 }\n")
	// A test that does not type-check: its test variant fails to load, so its test conversion fails.
	writeModuleFile(t, filepath.Join(moduleDir, "aa", "aa_test.go"),
		"package aa\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { var s string = A(); _ = s }\n")
	writeModuleFile(t, filepath.Join(moduleDir, "zz", "zz.go"), "package zz\n\nfunc Z() int { return 2 }\n")
	writeModuleFile(t, filepath.Join(moduleDir, "zz", "zz_test.go"),
		"package zz\n\nimport \"testing\"\n\nfunc TestZ(t *testing.T) { _ = Z() }\n")

	outRoot := filepath.Join(root, "out")
	output, err := runTestsRecurse(t, moduleDir, outRoot)

	if err == nil {
		t.Errorf("exit 0; want nonzero, since aa's tests failed to convert\n%s", output)
	}

	for _, want := range []string{
		"-tests example.test/failgo/aa: conversion failed: Failed to convert package tests in",
		"-tests example.test/failgo/zz: converted",
		"phase B: 1 of 2 package(s) failed:",
		"  example.test/failgo/aa: conversion failed: ",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("output does not contain %q\n%s", want, output)
		}
	}

	if projects, _ := filepath.Glob(filepath.Join(outRoot, "src", "example.test", "failgo", "zz", "*.tests.csproj")); len(projects) != 1 {
		t.Errorf("zz/ has test projects %v; want one: a failure in aa/ must not stop it\n%s", projects, output)
	}
}

// TestTestsRecurseRootsTheImportOfAPackageNamedUnlikeItsDirectory pins PKG-NAME-DIR-SHADOW through the -tests
// pipeline. Directory ustr declares `package strings` and imports the standard strings, so the package's own class
// strings_package sits in its own namespace and a bare `using strings = strings_package;` binds it instead of the
// standard one. The production file and the white-box test file both emitted that bare alias before the own class
// was keyed by the package NAME as well as the directory; the external `package strings_test` file was already
// rooted, because it imports the package and so reaches its class through the closure. All three must be rooted.
func TestTestsRecurseRootsTheImportOfAPackageNamedUnlikeItsDirectory(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a module with its tests")
	}

	root := t.TempDir()
	moduleDir := filepath.Join(root, "pnsprobe")
	outRoot := filepath.Join(root, "out")

	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/pnsprobe\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(moduleDir, "ustr", "lib.go"),
		"package strings\n\nimport \"strings\"\n\nfunc Shout(s string) string {\n\treturn strings.ToUpper(s)\n}\n")
	writeModuleFile(t, filepath.Join(moduleDir, "ustr", "internal_test.go"),
		"package strings\n\nimport (\n\t\"strings\"\n\t\"testing\"\n)\n\n"+
			"func TestShoutInternal(t *testing.T) {\n\tif Shout(\"a\") != strings.ToUpper(\"a\") {\n\t\tt.Fatal(\"shout\")\n\t}\n}\n")
	writeModuleFile(t, filepath.Join(moduleDir, "ustr", "lib_test.go"),
		"package strings_test\n\nimport (\n\t\"strings\"\n\t\"testing\"\n\n\tus \"example.test/pnsprobe/ustr\"\n)\n\n"+
			"func TestShoutExternal(t *testing.T) {\n\tif us.Shout(\"b\") != strings.ToUpper(\"b\") {\n\t\tt.Fatal(\"shout\")\n\t}\n}\n")

	output, err := runTestsRecurse(t, moduleDir, outRoot)

	if err != nil {
		t.Fatalf("go2cs -tests -recurse failed: %v\n%s", err, output)
	}

	pkgDir := filepath.Join(outRoot, "src", "example.test", "pnsprobe", "ustr")

	for _, name := range []string{"lib.cs", "internal_test.cs", "lib_test.cs"} {
		emitted := readGenerated(t, filepath.Join(pkgDir, name))

		if strings.Contains(emitted, "using strings = strings_package;") {
			t.Errorf("%s binds the package's own class: bare `using strings = strings_package;`", name)
		}

		if !strings.Contains(emitted, "using strings = go.strings_package;") && !strings.Contains(emitted, "using strings = global::go.strings_package;") {
			t.Errorf("%s does not root the standard strings import:\n%s", name, emitted)
		}
	}
}

// TestTestsRecurseEscapesTheRootAProductionFileSharesWithItsTests: the recompile model compiles a package's production
// files into its test assembly, and a package only the tests reach can put a namespace `go.go` there (a go/* package,
// or a module whose host begins `go.`, as go.opentelemetry.io reaches grpc's internal/stats tests). A production
// using written `go.<path>` then bound its `go` to that one (CS0234). The using escapes the root, `global::go.`, which
// binds the same in the production assembly. Package c is the control: nothing its tests reach is under go.go.
//
// Package f's tests import a package below the one that f imports, as controller-runtime's pkg/controller does with
// pkg/manager/signals. `b` is a namespace in that test assembly, so the alias is renamed in the production file (CS0576).
func TestTestsRecurseEscapesTheRootAProductionFileSharesWithItsTests(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a module with its tests")
	}

	root := t.TempDir()
	moduleDir := filepath.Join(root, "rooted")
	outRoot := filepath.Join(root, "out")

	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/rooted\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(moduleDir, "b", "b.go"), "package b\n\nfunc B() int { return 2 }\n")

	writeModuleFile(t, filepath.Join(moduleDir, "b", "sig", "sig.go"), "package sig\n\nfunc Four() int { return 4 }\n")

	for _, pkg := range []string{"a", "c", "f"} {
		writeModuleFile(t, filepath.Join(moduleDir, pkg, pkg+".go"),
			"package "+pkg+"\n\nimport \"example.test/rooted/b\"\n\nfunc Twice() int { return 2 * b.B() }\n")
	}

	writeModuleFile(t, filepath.Join(moduleDir, "a", "a_test.go"), "package a\n\nimport (\n\t\"go/token\"\n\t\"testing\"\n)\n\n"+
		"func TestTwice(t *testing.T) {\n\tif Twice() != 4 || token.ADD.String() != \"+\" {\n\t\tt.Fatal(Twice())\n\t}\n}\n")
	writeModuleFile(t, filepath.Join(moduleDir, "c", "c_test.go"), "package c\n\nimport \"testing\"\n\n"+
		"func TestTwice(t *testing.T) {\n\tif Twice() != 4 {\n\t\tt.Fatal(Twice())\n\t}\n}\n")

	writeModuleFile(t, filepath.Join(moduleDir, "f", "f_test.go"), "package f_test\n\nimport (\n\t\"testing\"\n\n\t\"example.test/rooted/b/sig\"\n\t\"example.test/rooted/f\"\n)\n\n"+
		"func TestTwice(t *testing.T) {\n\tif f.Twice() != sig.Four() {\n\t\tt.Fatal(f.Twice())\n\t}\n}\n")

	// Packages d and e/d both publish an alias `d.D`, so the external test constructs the alias's target by its full
	// name, and that name is rooted the same way.
	writeModuleFile(t, filepath.Join(moduleDir, "internal", "d", "d.go"), "package d\n\ntype D struct{ n int }\n")
	writeModuleFile(t, filepath.Join(moduleDir, "d", "d.go"), "package d\n\nimport \"example.test/rooted/internal/d\"\n\ntype D = d.D\n")
	writeModuleFile(t, filepath.Join(moduleDir, "e", "d", "d.go"), "package d\n\ntype E struct{ N int }\n\ntype D = E\n")
	writeModuleFile(t, filepath.Join(moduleDir, "d", "d_test.go"), "package d_test\n\nimport (\n\t\"go/token\"\n\t\"testing\"\n\n\t\"example.test/rooted/d\"\n)\n\n"+
		"func TestD(t *testing.T) {\n\tif any(d.D{}) == nil || token.ADD.String() != \"+\" {\n\t\tt.Fatal(\"D\")\n\t}\n}\n")
	writeModuleFile(t, filepath.Join(moduleDir, "d", "e_test.go"), "package d_test\n\nimport (\n\t\"testing\"\n\n\t\"example.test/rooted/e/d\"\n)\n\n"+
		"func TestE(t *testing.T) {\n\tif (d.D{N: 2}).N != 2 {\n\t\tt.Fatal(\"E\")\n\t}\n}\n")

	output, err := runTestsRecurse(t, moduleDir, outRoot)

	if err != nil {
		t.Fatalf("go2cs -tests -recurse failed: %v\n%s", err, output)
	}

	emitted, want := readGenerated(t, filepath.Join(outRoot, "src", "example.test", "rooted", "d", "d_test.cs")), "new global::go.example.test.rooted.@internal.d_package.D("

	if !strings.Contains(emitted, want) {
		t.Errorf("d_test.cs: want %s\n%s", want, emitted)
	}

	for pkg, want := range map[string]string{"a": "using b = global::go.example.test.rooted.b_package;", "c": "using b = go.example.test.rooted.b_package;", "f": "using Δb = go.example.test.rooted.b_package;"} {
		if emitted := readGenerated(t, filepath.Join(outRoot, "src", "example.test", "rooted", pkg, pkg+".cs")); !strings.Contains(emitted, want) {
			t.Errorf("%s.cs: want %s\n%s", pkg, want, emitted)
		}
	}
}

// writeClosedInstanceModule writes the closed-instance fixture: production package gp declares a generic type its own
// package converts to a non-generic interface only from inside a generic function, so production records the pair by
// its OPEN definition (`GoImplement(typeof(box<>), typeof(Getter), Pointer = true)`). Its tests convert CLOSED
// instances, the shape of client-go's tools/cache typed_test.go (`&typedResourceEventHandler[*v1.Pod]{}`) and
// util/workqueue's rate_limiting_queue_test.go (`&delayingType[any]{}`), both internal tests.
func writeClosedInstanceModule(t *testing.T, root string) string {
	t.Helper()

	moduleDir := filepath.Join(root, "arity")

	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/arity\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(moduleDir, "gp", "gp.go"), `package gp

// Getter mentions no type parameter: every instantiation satisfies it the same way.
type Getter interface{ Get() any }

type box[T any] struct{ v T }

func (b *box[T]) Get() any { return b.v }

// Box is the exported twin of box.
type Box[T any] struct{ V T }

func (b *Box[T]) Get() any { return b.V }

// NewGetter is the production-package control: an open cast, recorded by the open definition.
func NewGetter[T any](v T) Getter { return &box[T]{v: v} }

// NewBoxGetter records the exported pair the same way.
func NewBoxGetter[T any](v T) Getter { return &Box[T]{V: v} }
`)
	// (a) The internal test converts a closed instance of the UNEXPORTED production generic.
	writeModuleFile(t, filepath.Join(moduleDir, "gp", "gp_internal_test.go"), `package gp

import "testing"

func TestClosedInstanceInternal(t *testing.T) {
	var g Getter = &box[int]{v: 7}
	if g.Get() != 7 {
		t.Fatalf("got %v", g.Get())
	}
	if NewGetter("x").Get() != "x" {
		t.Fatal("production control")
	}
}
`)
	// (b) The external test can reach only the EXPORTED generic.
	writeModuleFile(t, filepath.Join(moduleDir, "gp", "gp_external_test.go"), `package gp_test

import (
	"testing"

	"example.test/arity/gp"
)

func TestClosedInstanceExternal(t *testing.T) {
	var g gp.Getter = &gp.Box[int]{V: 9}
	if g.Get() != 9 {
		t.Fatalf("got %v", g.Get())
	}
}
`)
	// (c) A FOREIGN, non-test consumer of the exported open pair.
	writeModuleFile(t, filepath.Join(moduleDir, "consumer", "consumer.go"), `package consumer

import "example.test/arity/gp"

func Get() any {
	var g gp.Getter = &gp.Box[string]{V: "c"}
	return g.Get()
}
`)
	writeModuleFile(t, filepath.Join(moduleDir, "consumer", "consumer_test.go"), `package consumer

import "testing"

func TestForeignConsumer(t *testing.T) {
	if Get() != "c" {
		t.Fatalf("got %v", Get())
	}
}
`)

	return moduleDir
}

// TestTestsRecurseClosedInstanceReusesProductionAdapter: an internal test's cast of a CLOSED instance of a production
// generic names production's ONE generic adapter and records nothing of its own. The test re-recorded the closed
// instance, which go2cs-gen realizes as a closed non-generic adapter, while the cast trailed the type arguments for a
// generic one: `new gp_test_package.gp_boxжGetter<nint>(…)`, CS0308 (client-go's tools/cache and util/workqueue test
// projects). The external test, the foreign consumer and production itself are controls whose emission must not move.
func TestTestsRecurseClosedInstanceReusesProductionAdapter(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a module with its tests")
	}

	root := t.TempDir()
	moduleDir := writeClosedInstanceModule(t, root)
	outRoot := filepath.Join(root, "out")

	output, err := runTestsRecurse(t, moduleDir, outRoot)

	if err != nil {
		t.Fatalf("go2cs -tests -recurse failed: %v\n%s", err, output)
	}

	gpDir := filepath.Join(outRoot, "src", "example.test", "arity", "gp")
	internalTest := readGenerated(t, filepath.Join(gpDir, "gp_internal_test.cs"))

	if !strings.Contains(internalTest, "new global::go.example.test.arity.gp_package.boxжGetter<nint>(") {
		t.Errorf("(a) the internal test's closed-instance cast does not name production's generic adapter:\n%s", internalTest)
	}

	if strings.Contains(internalTest, "gp_boxжGetter") {
		t.Errorf("(a) the internal test names a closed adapter of its own (CS0308 against its type arguments):\n%s", internalTest)
	}

	testInfo := readGenerated(t, filepath.Join(gpDir, "package_test_info.cs"))

	for _, line := range strings.Split(testInfo, "\n") {
		if strings.Contains(line, "GoImplement") && strings.Contains(line, "box<") {
			t.Errorf("(a) the test assembly records the production pair again: %s", strings.TrimSpace(line))
		}
	}

	consumerDir := filepath.Join(outRoot, "src", "example.test", "arity", "consumer")

	controls := map[string]string{
		filepath.Join(gpDir, "gp_external_test.cs"): "new gp_BoxжGetter<nint>(",
		filepath.Join(consumerDir, "consumer.cs"):   "new gp_BoxжGetter<@string>(",
		filepath.Join(gpDir, "gp.cs"):               "new boxжGetter<T>(",
	}

	for path, want := range controls {
		if emitted := readGenerated(t, path); !strings.Contains(emitted, want) {
			t.Errorf("control %s no longer emits %s:\n%s", filepath.Base(path), want, emitted)
		}
	}
}

// TestTestsRecurseClosedInstanceBuildsAndRuns is the same fixture built and run against go test: (a) failed to compile
// before (CS0308), and (b), (c) and the production control must stay validated.
func TestTestsRecurseClosedInstanceBuildsAndRuns(t *testing.T) {
	if os.Getenv(testsE2EEnv) != "1" {
		t.Skipf("opt-in (%s=1): builds and runs the converted tests against the converted standard library", testsE2EEnv)
	}

	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Fatalf("%s=1 needs the .NET SDK on PATH: %v", testsE2EEnv, err)
	}

	root := t.TempDir()
	moduleDir := writeClosedInstanceModule(t, root)

	output, err := runTestsRecurseAction(t, "all", moduleDir, filepath.Join(root, "out"))

	if err != nil {
		t.Errorf("go2cs -tests -recurse -test-action all failed: %v\n%s", err, output)
	}

	for _, want := range []string{"-tests example.test/arity/gp: validated", "-tests example.test/arity/consumer: validated"} {
		if !strings.Contains(output, want) {
			t.Errorf("missing %q\n%s", want, output)
		}
	}
}

// writeProductionWitnessModule is a package whose production files instantiate a witnessed generic with a pointer (X)
// and a func value (F), and whose internal test instantiates it with both again and with a type of its own (Z), the
// MCP Go SDK's shape.
func writeProductionWitnessModule(t *testing.T, root string) string {
	t.Helper()

	moduleDir := filepath.Join(root, "witness")
	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/witness\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(moduleDir, "pw", "pw.go"), `package pw

type Params interface {
	isParams()
	Kind() string
}

type X struct{ t string }

func (x *X) isParams() {}

func (x *X) Kind() string {
	if x == nil {
		return "X"
	}
	return x.t
}

type Req[P Params] struct{ P P }

func (r *Req[P]) Zero() string {
	var p P
	return p.Kind()
}

func Handle(h func(*Req[*X]) string) string { return h(&Req[*X]{P: &X{"run"}}) }

func Production() string {
	return Handle(func(r *Req[*X]) string { return r.Zero() + r.P.Kind() })
}

type F func() string

func (F) isParams() {}

func (f F) Kind() string {
	if f == nil {
		return "F"
	}
	return f()
}

func Use[P Params](p P) string {
	var z P
	return z.Kind() + p.Kind()
}

func Funcs() string { return Use(F(func() string { return "f" })) }
`)
	writeModuleFile(t, filepath.Join(moduleDir, "pw", "pw_internal_test.go"), `package pw

import "testing"

type Z struct{}

func (*Z) isParams() {}

func (*Z) Kind() string { return "Z" }

func TestProductionsPointer(t *testing.T) {
	got := Handle(func(r *Req[*X]) string { return r.Zero() + "/" + r.P.Kind() })
	if got != "X/run" || Production() != "Xrun" {
		t.Error(got, Production())
	}
}

func TestProductionsFunc(t *testing.T) {
	got := Use(F(func() string { return "g" }))
	if got != "Fg" || Funcs() != "Ff" {
		t.Error(got, Funcs())
	}
}

func TestTestOnlyType(t *testing.T) {
	r := &Req[*Z]{P: &Z{}}
	if got := r.Zero() + r.P.Kind(); got != "ZZ" {
		t.Error(got)
	}
}
`)
	writeModuleFile(t, filepath.Join(moduleDir, "pw", "pw_external_test.go"), `package pw_test

import (
	"testing"

	"example.test/witness/pw"
)

func TestExternal(t *testing.T) {
	got := pw.Handle(func(r *pw.Req[*pw.X]) string { return r.Zero() + "+" + r.P.Kind() })
	if got != "X+run" {
		t.Error(got)
	}
}
`)

	return moduleDir
}

// TestTestsRecurseVariantsUseProductionsWitnesses: a test file's `Req[*X]` is the type production's signatures name, so
// the variant declares no second `XжParamsΔshape` (nor a `FᴠParamsΔshape`) for its files to bind (CS1661, CS1678: the
// MCP Go SDK's main package). The witness over the test's own type is still the variant's (the control).
func TestTestsRecurseVariantsUseProductionsWitnesses(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a module with its tests")
	}

	root := t.TempDir()
	moduleDir := writeProductionWitnessModule(t, root)
	outRoot := filepath.Join(root, "out")

	output, err := runTestsRecurse(t, moduleDir, outRoot)

	if err != nil {
		t.Fatalf("go2cs -tests -recurse failed: %v\n%s", err, output)
	}

	dir := filepath.Join(outRoot, "src", "example.test", "witness", "pw")
	production := readGenerated(t, filepath.Join(dir, "package_info.cs"))
	tests := readGenerated(t, filepath.Join(dir, "package_info_internal_test.cs")) + readGenerated(t, filepath.Join(dir, "package_test_info.cs"))

	// F, a func type, takes the constraint's dynamic witness, which nothing declares per type (issue 142).
	for name, declared := range map[string]bool{"XжParamsΔshape": true, "FᴠParamsΔshape": false} {
		declaration := "partial struct " + name + " "

		if strings.Contains(production, declaration) != declared {
			t.Errorf("production declares %s: %v, want %v:\n%s", name, !declared, declared, production)
		}

		if strings.Contains(tests, declaration) {
			t.Errorf("a test variant declares production's %s again:\n%s", name, tests)
		}
	}

	if !strings.Contains(tests, "partial struct ZжParamsΔshape ") {
		t.Errorf("control: the variant no longer declares the witness over its own type:\n%s", tests)
	}
}

// TestTestsRecurseProductionsWitnessesBuildAndRun is the same module built and run against go test.
func TestTestsRecurseProductionsWitnessesBuildAndRun(t *testing.T) {
	if os.Getenv(testsE2EEnv) != "1" {
		t.Skipf("opt-in (%s=1): builds and runs the converted tests against the converted standard library", testsE2EEnv)
	}

	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Fatalf("%s=1 needs the .NET SDK on PATH: %v", testsE2EEnv, err)
	}

	root := t.TempDir()
	moduleDir := writeProductionWitnessModule(t, root)

	output, err := runTestsRecurseAction(t, "all", moduleDir, filepath.Join(root, "out"))

	if err != nil {
		t.Errorf("go2cs -tests -recurse -test-action all failed: %v\n%s", err, output)
	}

	if want := "-tests example.test/witness/pw: validated"; !strings.Contains(output, want) {
		t.Errorf("missing %q\n%s", want, output)
	}
}

// writeDumpsModule is a module whose one test reads a dump of all goroutines and counts the frames go test's has: every
// goroutine of a test, and main's while it waits for one, stands in testing.tRunner, and main's alone in testing.(*M).Run.
// Leak checkers in many modules (go.uber.org/goleak, grpc's internal/leakcheck) pass over the framework's goroutines so.
func writeDumpsModule(t *testing.T, root string) string {
	t.Helper()

	moduleDir := filepath.Join(root, "dumps")
	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/dumps\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(moduleDir, "dumps.go"), "package dumps\n")
	writeModuleFile(t, filepath.Join(moduleDir, "dumps_test.go"), `package dumps

import (
	"runtime"
	"slices"
	"strings"
	"testing"
)

// frames are the function names of each goroutine of a dump of all goroutines, the calling goroutine's first.
func frames() [][]string {
	buf := make([]byte, 1<<20)
	buf = buf[:runtime.Stack(buf, true)]
	var goroutines [][]string

	for _, block := range strings.Split(strings.TrimSpace(string(buf)), "\n\n") {
		var names []string
		lines := strings.Split(block, "\n")

		if !strings.HasPrefix(lines[0], "goroutine ") {
			continue
		}

		for _, line := range lines[1:] {
			if open := strings.LastIndex(line, "("); open > 0 && !strings.HasPrefix(line, "\t") && !strings.HasPrefix(line, "created by ") {
				names = append(names, line[:open])
			}
		}

		goroutines = append(goroutines, names)
	}

	return goroutines
}

var dumped [][]string

func TestParked(t *testing.T) {
	t.Parallel()
}

func TestDumps(t *testing.T) {
	// Dumped from a subtest: this test's two goroutines, the parked one and main's, which waits in (*T).Run.
	t.Run("dump", func(t *testing.T) { dumped = frames() })

	for _, names := range dumped {
		t.Log(strings.Join(names, " <- "))
	}

	with := func(name string) (found int) {
		for _, names := range dumped {
			if slices.Contains(names, name) {
				found++
			}
		}
		return found
	}

	if len(dumped) != 4 {
		t.Errorf("%d goroutines", len(dumped))
	}

	if found := with("testing.tRunner"); found != len(dumped) {
		t.Errorf("testing.tRunner is in %d of %d goroutines", found, len(dumped))
	}

	if found := with("testing.(*M).Run"); found != 1 {
		t.Errorf("testing.(*M).Run is in %d goroutines", found)
	}
}
`)

	return moduleDir
}

// TestTestsRecurseTestRunDumpsNameTheFramesGoNames runs writeDumpsModule's test against go test.
func TestTestsRecurseTestRunDumpsNameTheFramesGoNames(t *testing.T) {
	if os.Getenv(testsE2EEnv) != "1" {
		t.Skipf("opt-in (%s=1): builds and runs the converted tests against the converted standard library", testsE2EEnv)
	}

	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Fatalf("%s=1 needs the .NET SDK on PATH: %v", testsE2EEnv, err)
	}

	root := t.TempDir()
	output, err := runTestsRecurseAction(t, "all", writeDumpsModule(t, root), filepath.Join(root, "out"))

	if err != nil {
		t.Errorf("go2cs -tests -recurse -test-action all failed: %v\n%s", err, output)
	}
}

// writeSourcePathModule is a module whose test reads files beside its sources, found by the name runtime.Caller gives
// them: its own, and a helper package's, as google.golang.org/grpc's testdata.Path finds its certificates.
func writeSourcePathModule(t *testing.T, root string) string {
	t.Helper()

	moduleDir := filepath.Join(root, "sourcepaths")
	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/sourcepaths\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(moduleDir, "certs", "greeting.txt"), "hello")
	writeModuleFile(t, filepath.Join(moduleDir, "certs", "certs.go"), `package certs

import (
	"path/filepath"
	"runtime"
)

// Path names a file beside this source.
func Path(name string) string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), name)
}
`)
	writeModuleFile(t, filepath.Join(moduleDir, "read_test.go"), `package sourcepaths

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"example.test/sourcepaths/certs"
)

func TestReadsBesideItsSources(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)

	if !filepath.IsAbs(file) {
		t.Errorf("runtime.Caller names this file %q, not by its full path", file)
	}

	for _, path := range []string{certs.Path("greeting.txt"), filepath.Join(filepath.Dir(file), "certs", "greeting.txt")} {
		if data, err := os.ReadFile(path); err != nil || string(data) != "hello" {
			t.Errorf("read %q, %v", data, err)
		}
	}
}
`)
	writeModuleFile(t, filepath.Join(moduleDir, "doc.go"), "package sourcepaths\n")

	return moduleDir
}

// TestTestsRecurseRecordsSourcePathsAsGoTestDoes holds the position maps of a module's test conversion: the sources'
// full paths, as go test's binary holds them, and go build -trimpath's form where the command line says -trimpath.
func TestTestsRecurseRecordsSourcePathsAsGoTestDoes(t *testing.T) {
	root := t.TempDir()
	moduleDir := writeSourcePathModule(t, root)

	for name, arm := range map[string]struct {
		flags []string
		want  string
	}{
		"default":  {nil, filepath.ToSlash(filepath.Join(moduleDir, "certs", "certs.go"))},
		"trimpath": {[]string{"-trimpath"}, "example.test/sourcepaths@/certs/certs.go"},
	} {
		outRoot := filepath.Join(root, "out-"+name)

		if output, err := runTestsRecurseAction(t, "convert", moduleDir, outRoot, arm.flags...); err != nil {
			t.Fatalf("%s: %v\n%s", name, err, output)
		}

		record := filepath.Join(outRoot, "src", "example.test", "sourcepaths", "certs", "package_info.cs")
		content, err := os.ReadFile(record)

		if err != nil {
			t.Fatal(err)
		}

		if !strings.Contains(string(content), `"`+arm.want+`"`) {
			t.Errorf("%s: %s holds no %q", name, record, arm.want)
		}
	}
}

// TestTestsRecurseTestRunReadsBesideItsSources runs writeSourcePathModule's test against go test.
func TestTestsRecurseTestRunReadsBesideItsSources(t *testing.T) {
	if os.Getenv(testsE2EEnv) != "1" {
		t.Skipf("opt-in (%s=1): builds and runs the converted tests against the converted standard library", testsE2EEnv)
	}

	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Fatalf("%s=1 needs the .NET SDK on PATH: %v", testsE2EEnv, err)
	}

	root := t.TempDir()
	output, err := runTestsRecurseAction(t, "all", writeSourcePathModule(t, root), filepath.Join(root, "out"))

	if err != nil {
		t.Errorf("go2cs -tests -recurse -test-action all failed: %v\n%s", err, output)
	}
}

// writeSuiteModule is a module whose test methods a runner finds by reflection, as google.golang.org/grpc's
// grpctest.RunSubTests does. methods_test.go holds only methods of a type suite_test.go declares, and a benchmark;
// helper_test.go holds an example and the type and method only the example needs.
func writeSuiteModule(t *testing.T, root string) string {
	t.Helper()

	moduleDir := filepath.Join(root, "suites")
	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/suites\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(moduleDir, "suites.go"), "package suites\n")
	writeModuleFile(t, filepath.Join(moduleDir, "suite_test.go"), `package suites

import (
	"reflect"
	"strings"
	"testing"
)

type suite struct{}

func TestSuite(t *testing.T) {
	value := reflect.ValueOf(suite{})

	for i := range value.NumMethod() {
		if name := value.Type().Method(i).Name; strings.HasPrefix(name, "Test") {
			t.Run(name, func(t *testing.T) { value.Method(i).Call([]reflect.Value{reflect.ValueOf(t)}) })
		}
	}
}
`)
	writeModuleFile(t, filepath.Join(moduleDir, "methods_test.go"), `package suites

import "testing"

func (suite) TestFromAnotherFile(t *testing.T) {}

func BenchmarkNothing(b *testing.B) {}
`)
	writeModuleFile(t, filepath.Join(moduleDir, "helper_test.go"), `package suites

import "fmt"

type zero struct{}

func (zero) String() string { return "zero" }

func ExampleZero() {
	fmt.Println(zero{})
	// Output: zero
}
`)

	return moduleDir
}

// TestTestsRecurseCompilesMethodsOfAnotherFilesType holds which of writeSuiteModule's test files are compiled: the
// methods of another file's type are, and a file whose methods only its own type has stays out with its example.
func TestTestsRecurseCompilesMethodsOfAnotherFilesType(t *testing.T) {
	root := t.TempDir()
	outRoot := filepath.Join(root, "out")

	if output, err := runTestsRecurseAction(t, "convert", writeSuiteModule(t, root), outRoot); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}

	content, err := os.ReadFile(filepath.Join(outRoot, "src", "example.test", "suites", testManifestFileName))

	if err != nil {
		t.Fatal(err)
	}

	var manifest testManifest

	if err := json.Unmarshal(content, &manifest); err != nil {
		t.Fatal(err)
	}

	got := make(map[string]string)

	for _, source := range manifest.TestSources {
		got[source.Path] = source.Status
	}

	for path, want := range map[string]string{"methods_test.go": "included", "helper_test.go": compileExcludedSourceStatus} {
		if got[path] != want {
			t.Errorf("%s is %q, want %q (%v)", path, got[path], want, got)
		}
	}
}

// TestTestsRecurseTestRunRunsMethodsOfAnotherFilesType runs writeSuiteModule's tests against go test.
func TestTestsRecurseTestRunRunsMethodsOfAnotherFilesType(t *testing.T) {
	if os.Getenv(testsE2EEnv) != "1" {
		t.Skipf("opt-in (%s=1): builds and runs the converted tests against the converted standard library", testsE2EEnv)
	}

	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Fatalf("%s=1 needs the .NET SDK on PATH: %v", testsE2EEnv, err)
	}

	root := t.TempDir()
	output, err := runTestsRecurseAction(t, "all", writeSuiteModule(t, root), filepath.Join(root, "out"))

	if err != nil {
		t.Errorf("go2cs -tests -recurse -test-action all failed: %v\n%s", err, output)
	}
}

// writeTestVarsModule is a module whose test files register names from package variables that nothing reads, as
// go.uber.org's and Kubernetes' suites register their cases (gocheck's `var _ = Suite(...)`, ginkgo's
// `var _ = Describe(...)`), and an init that reads what they registered.
func writeTestVarsModule(t *testing.T, root string) string {
	t.Helper()

	moduleDir := filepath.Join(root, "testvars")
	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/testvars\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(moduleDir, "testvars.go"), "package testvars\n")
	writeModuleFile(t, filepath.Join(moduleDir, "reg", "reg.go"),
		"package reg\n\nvar Names []string\n\nfunc Register(name string) bool {\n\tNames = append(Names, name)\n\treturn true\n}\n")
	writeModuleFile(t, filepath.Join(moduleDir, "vars_test.go"), `package testvars

import (
	"testing"

	"example.test/testvars/reg"
)

var _ = reg.Register("blank variable of a test file")

var unread = reg.Register("unread variable of a test file")

var atInit int

func init() {
	atInit = len(reg.Names)
}

func TestRegistered(t *testing.T) {
	if atInit < 2 {
		t.Errorf("init saw %d names", atInit)
	}

	if len(reg.Names) != 3 {
		t.Errorf("registered %q", reg.Names)
	}
}
`)
	writeModuleFile(t, filepath.Join(moduleDir, "external_test.go"),
		"package testvars_test\n\nimport \"example.test/testvars/reg\"\n\nvar _ = reg.Register(\"blank variable of an external test file\")\n")

	return moduleDir
}

// TestTestsRecurseHostRunsTheTestFilesVariables holds the converted test host to running them before the first test.
func TestTestsRecurseHostRunsTheTestFilesVariables(t *testing.T) {
	root := t.TempDir()
	outRoot := filepath.Join(root, "out")

	if output, err := runTestsRecurseAction(t, "convert", writeTestVarsModule(t, root), outRoot); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}

	projectDir := filepath.Join(outRoot, "src", "example.test", "testvars")

	for file, class := range map[string]string{testHostFileName: "testvars_internal_test_package", testExternalVarsFileName: "testvars_test_package"} {
		content := readGenerated(t, filepath.Join(projectDir, file))

		if want := "global::go.builtin.initPackageVars(typeof(" + class + "));"; !strings.Contains(content, want) {
			t.Errorf("%s holds no %q\n%s", file, want, content)
		}
	}

	// Go's order: the internal test files' init functions, the external package's variables, its init functions.
	project := readGenerated(t, filepath.Join(projectDir, "example.test.testvars.tests.csproj"))
	last := -1

	for _, file := range []string{testHostFileName, "vars_test.cs", testExternalVarsFileName, "external_test.cs"} {
		next := strings.Index(project, "<Compile Include=\""+file+"\"")

		if next <= last {
			t.Errorf("%s is missing or out of order:\n%s", file, project)
		}

		last = next
	}
}

// TestTestsRecurseTestRunRunsTheTestFilesVariables runs writeTestVarsModule's test against go test.
func TestTestsRecurseTestRunRunsTheTestFilesVariables(t *testing.T) {
	if os.Getenv(testsE2EEnv) != "1" {
		t.Skipf("opt-in (%s=1): builds and runs the converted tests against the converted standard library", testsE2EEnv)
	}

	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Fatalf("%s=1 needs the .NET SDK on PATH: %v", testsE2EEnv, err)
	}

	root := t.TempDir()
	output, err := runTestsRecurseAction(t, "all", writeTestVarsModule(t, root), filepath.Join(root, "out"))

	if err != nil {
		t.Errorf("go2cs -tests -recurse -test-action all failed: %v\n%s", err, output)
	}
}

// TestTestsRecurseLeavesANestedModulesTestsAlone: a module whose path lies under the input module's is another module
// (go.opentelemetry.io/otel/metric under go.opentelemetry.io/otel). `go test ./...` does not run its tests, so -tests
// does not convert them.
func TestTestsRecurseLeavesANestedModulesTestsAlone(t *testing.T) {
	root := t.TempDir()
	moduleDir := filepath.Join(root, "mono")

	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"),
		"module example.test/mono\n\ngo 1.23\n\nrequire example.test/mono/sub v0.0.0\n\nreplace example.test/mono/sub => ../sub\n")
	writeModuleFile(t, filepath.Join(moduleDir, "mono.go"), "package mono\n\nimport \"example.test/mono/sub\"\n\nvar Two = sub.One() + 1\n")
	writeModuleFile(t, filepath.Join(moduleDir, "mono_test.go"),
		"package mono\n\nimport \"testing\"\n\nfunc TestTwo(t *testing.T) {\n\tif Two != 2 {\n\t\tt.Fatal(Two)\n\t}\n}\n")
	writeModuleFile(t, filepath.Join(root, "sub", "go.mod"), "module example.test/mono/sub\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(root, "sub", "sub.go"), "package sub\n\nfunc One() int { return 1 }\n")
	writeModuleFile(t, filepath.Join(root, "sub", "sub_test.go"),
		"package sub\n\nimport \"testing\"\n\nfunc TestOfTheNestedModule(t *testing.T) {}\n")

	outRoot := filepath.Join(root, "out")
	output, err := runTestsRecurseAction(t, "convert", moduleDir, outRoot)

	if err != nil {
		t.Fatalf("%v\n%s", err, output)
	}

	hosts, err := filepath.Glob(filepath.Join(outRoot, "src", "example.test", "mono", "*", testHostFileName))

	if err != nil || len(hosts) != 0 {
		t.Errorf("the nested module's tests were converted: %v %v\n%s", hosts, err, output)
	}

	readGenerated(t, filepath.Join(outRoot, "src", "example.test", "mono", testHostFileName))
}

// TestTestsRecurseTestRunReachesAMethodPromotedTwoEmbedsDeep: an unexported interface method that a struct promotes
// through an embedded struct (go.opentelemetry.io/otel/trace's `nonRecordingSpan{noopSpan{embedded.Span}}`), with the
// struct converted to the interface by the test files. The adapter the test project mints named the method in the
// package class, which holds none that takes the struct (CS1501), so the package's tests did not build.
func TestTestsRecurseTestRunReachesAMethodPromotedTwoEmbedsDeep(t *testing.T) {
	if os.Getenv(testsE2EEnv) != "1" {
		t.Skipf("opt-in (%s=1): builds and runs the converted tests against the converted standard library", testsE2EEnv)
	}

	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Fatalf("%s=1 needs the .NET SDK on PATH: %v", testsE2EEnv, err)
	}

	root := t.TempDir()
	moduleDir := filepath.Join(root, "deep")

	writeModuleFile(t, filepath.Join(moduleDir, "go.mod"), "module example.test/deep\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(moduleDir, "sub", "sub.go"), "package sub\n\ntype Marker interface{ marker() }\n")
	writeModuleFile(t, filepath.Join(moduleDir, "deep.go"),
		"package deep\n\nimport \"example.test/deep/sub\"\n\ntype Span interface {\n\tsub.Marker\n\tName() string\n}\n\n"+
			"type noop struct{ sub.Marker }\n\nfunc (noop) Name() string { return \"noop\" }\n\n"+
			"type wrapped struct {\n\tnoop\n\n\tid int\n}\n\nfunc Wrap(id int) Span { return wrapped{id: id} }\n")
	writeModuleFile(t, filepath.Join(moduleDir, "deep_test.go"),
		"package deep\n\nimport \"testing\"\n\nfunc TestTwoEmbedsDeep(t *testing.T) {\n\tvar span Span = wrapped{id: 7}\n\n"+
			"\tif got := span.Name(); got != \"noop\" {\n\t\tt.Fatal(got)\n\t}\n\n"+
			"\tif _, ok := span.(wrapped); !ok || span != Wrap(7) || span == Wrap(8) {\n\t\tt.Fatalf(\"%#v\", span)\n\t}\n}\n")

	output, err := runTestsRecurseAction(t, "all", moduleDir, filepath.Join(root, "out"))

	if err != nil {
		t.Errorf("go2cs -tests -recurse -test-action all failed: %v\n%s", err, output)
	}
}
