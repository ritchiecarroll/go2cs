// packageBuildFiles_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The README's single-package line, `go2cs hello out` and then `dotnet build -p:go2csPath=<clone>/src/`, built the
// WINDOWS flavour of the standard library on linux and died at start on kernel32.dll (the .5 visitor walkthrough,
// linux/amd64, 2026-11-29, step B5). Every L3 package of the corpus took windows/amd64 when GoTargetOS/GoTargetArch
// were unset, and a plain package output set neither: -recurse and -tests write an output-root Directory.Build.props
// carrying the converted target (recurseTargetPlatformLines), a plain package conversion wrote nothing.
//
// These run the REAL command line, as the visitor does, so the hook in main.go is what is measured.

func runPackageConversion(t *testing.T, inputDir, outputDir string, extra ...string) {
	t.Helper()

	treeSrc, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}

	runPackageConversionWithRoot(t, treeSrc, inputDir, outputDir, extra...)
}

func runPackageConversionWithRoot(t *testing.T, go2csPath, inputDir, outputDir string, extra ...string) {
	t.Helper()

	args := append([]string{"-go2cspath", go2csPath}, extra...)
	args = append(args, inputDir, outputDir)

	cmd := exec.Command(driverBinary(t), args...)
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=")

	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go2cs %s: %v\n%s", strings.Join(args, " "), err, output)
	}
}

func writeHelloPackage(t *testing.T, dir string) {
	t.Helper()

	writeModuleFile(t, filepath.Join(dir, "go.mod"), "module example.test/hello\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(dir, "main.go"),
		"package main\n\nimport (\n\t\"fmt\"\n\t\"strings\"\n)\n\nfunc main() {\n\tfmt.Println(strings.ToUpper(\"hello\"))\n}\n")
}

// TestPackageConversionWritesTheTargetPlatform: a package converted outside every go2cs root gets an output-root
// Directory.Build.props that defaults GoTargetOS/GoTargetArch to the corpus flavour of the converted target and hands
// them to the referenced runtime projects, and a .targets that hands them to NuGet's restore walk. RED at f015f9e960:
// no file is written.
func TestPackageConversionWritesTheTargetPlatform(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a package")
	}

	base := t.TempDir()
	input := filepath.Join(base, "hello")
	output := filepath.Join(base, "out")
	writeHelloPackage(t, input)

	runPackageConversion(t, input, output)

	flavour := corpusFlavourOf(corpusLattice(), runtime.GOOS+"/"+runtime.GOARCH)
	props := readTestsHostFile(t, filepath.Join(output, "Directory.Build.props"))

	for _, want := range []string{
		packageBuildFileMarker,
		"<GoTargetOS>" + goosOfTarget(flavour) + "</GoTargetOS>",
		"<GoTargetArch>" + archOfTarget(flavour) + "</GoTargetArch>",
		"<ItemDefinitionGroup Condition=\"'$(GoTargetOS)/$(GoTargetArch)' != '$(GoHostTargetOS)/$(GoHostTargetArch)'\">",
		"<AdditionalProperties>GoTargetOS=$(GoTargetOS);GoTargetArch=$(GoTargetArch)</AdditionalProperties>",
		"<PropertyGroup Condition=\"'$(go2csPath)' == ''\">",
	} {
		if !strings.Contains(props, want) {
			t.Errorf("Directory.Build.props lacks %q:\n%s", want, props)
		}
	}

	// A plain package records no module root: that is a test host's concern.
	if strings.Contains(props, "GoModuleRoot") {
		t.Errorf("a plain package's Directory.Build.props records a module root:\n%s", props)
	}

	targets := readTestsHostFile(t, filepath.Join(output, "Directory.Build.targets"))

	if !strings.Contains(targets, "<_GenerateRestoreGraphProjectEntryInputProperties>") {
		t.Errorf("Directory.Build.targets does not hand the platform to the restore walk:\n%s", targets)
	}

	// An explicit -platforms is the target the props carries, not the host.
	other := filepath.Join(base, "out-darwin")
	runPackageConversion(t, input, other, "-platforms", "darwin/arm64")

	if props := readTestsHostFile(t, filepath.Join(other, "Directory.Build.props")); !strings.Contains(props, "<GoTargetOS>darwin</GoTargetOS>") ||
		!strings.Contains(props, "<GoTargetArch>arm64</GoTargetArch>") {
		t.Errorf("-platforms darwin/arm64 did not reach Directory.Build.props:\n%s", props)
	}
}

// TestPackageConversionWithNoRootWritesThePlatformAndNoPin is the visitor with no go2cs root configured: the configured
// root is not a go2cs root and none sits above the output, so there is nothing to pin go2csPath to. The platform is
// still written; the build names its root with -p:go2csPath.
func TestPackageConversionWithNoRootWritesThePlatformAndNoPin(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a package")
	}

	base := t.TempDir()
	input := filepath.Join(base, "hello")
	output := filepath.Join(base, "out")
	noRoot := filepath.Join(base, "no-root")
	writeHelloPackage(t, input)

	if err := os.MkdirAll(noRoot, 0o755); err != nil {
		t.Fatal(err)
	}

	runPackageConversionWithRoot(t, noRoot, input, output)

	flavour := corpusFlavourOf(corpusLattice(), runtime.GOOS+"/"+runtime.GOARCH)
	props := readTestsHostFile(t, filepath.Join(output, "Directory.Build.props"))

	for _, want := range []string{
		packageBuildFileMarker,
		"<GoTargetOS>" + goosOfTarget(flavour) + "</GoTargetOS>",
		"<GoTargetArch>" + archOfTarget(flavour) + "</GoTargetArch>",
	} {
		if !strings.Contains(props, want) {
			t.Errorf("Directory.Build.props lacks %q:\n%s", want, props)
		}
	}

	if strings.Contains(props, "'$(go2csPath)' == ''") || strings.Contains(props, "<go2csPath>") {
		t.Errorf("Directory.Build.props pins go2csPath with no go2cs root to pin it to:\n%s", props)
	}
}

// TestPackageConversionWritesNoBuildFilesInsideARoot: inside a go2cs root (the behavioral tree, the corpus) the root's
// own build files govern, so nothing is written there. This is what keeps the change off every committed tree.
func TestPackageConversionWritesNoBuildFilesInsideARoot(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: builds the converter and converts a package")
	}

	base := t.TempDir()
	input := filepath.Join(base, "hello")
	writeHelloPackage(t, input)

	root := filepath.Join(base, "root")
	writeModuleFile(t, filepath.Join(root, "core", "golib", "golib.csproj"), "<Project />\n")
	output := filepath.Join(root, "tests", "hello")

	runPackageConversion(t, input, output)

	for _, name := range []string{"Directory.Build.props", "Directory.Build.targets"} {
		if _, err := os.Stat(filepath.Join(output, name)); err == nil {
			t.Errorf("%s was written inside a go2cs root", name)
		}
	}
}

// TestPackageConversionBuildsAndRunsTheHostFlavour is the README's Usage line end to end, as a visitor types it:
// convert a package, `dotnet build -p:go2csPath=<clone>/src/` with no GoTargetOS, run it, and compare with go run.
// Before the output build files the build compiled the windows flavour off windows, and the program died at start
// on kernel32.dll. Opt-in, since the build takes the package's closure of the converted standard library; the hosted
// cgo-e2e stage sets it (filter ^TestPackageConversion), one leg per runner of the GOOS.
func TestPackageConversionBuildsAndRunsTheHostFlavour(t *testing.T) {
	if os.Getenv(testsE2EEnv) != "1" {
		t.Skipf("opt-in (%s=1): builds and runs a converted package against the converted standard library", testsE2EEnv)
	}

	dotnet := requireDotnetSdk(t, "net10.0")

	treeSrc, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}

	base := t.TempDir()
	input := filepath.Join(base, "hello")
	output := filepath.Join(base, "out")
	writeHelloPackage(t, input)

	goRun := exec.Command("go", "run", ".")
	goRun.Dir = input
	goRun.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=")
	want, err := goRun.CombinedOutput()
	if err != nil {
		t.Fatalf("go run: %v\n%s", err, want)
	}

	runPackageConversion(t, input, output)

	// A visitor's shell carries no platform. A hosted leg's does (os-matrix binds GoTargetOS/GoTargetArch for the job,
	// and MSBuild reads environment variables as properties), which built the right flavour with no output build files
	// at all: the first hosted red at 0dca1d2b47 read this arm PASS on linux. So both are removed here, by the filter
	// every cgo build already applies.
	visitor := cgoBuildEnvironment()

	build := exec.Command(dotnet, "build", "-p:go2csPath="+filepath.ToSlash(treeSrc)+"/")
	build.Dir = output
	build.Env = visitor
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("dotnet build: %v\n%s", err, out)
	}

	run := exec.Command(dotnet, "run", "--no-build")
	run.Dir = output
	run.Env = visitor
	got, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("dotnet run: %v\n%s", err, got)
	}

	if strings.TrimSpace(string(got)) != strings.TrimSpace(string(want)) {
		t.Errorf("dotnet run printed %q, go run %q", got, want)
	}
}
