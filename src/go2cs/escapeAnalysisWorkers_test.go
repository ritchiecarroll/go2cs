// escapeAnalysisWorkers_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"bytes"
	"fmt"
	"go/build"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The escape analysis runs one worker per file at once (performEscapeAnalysis). Until 2026-12-01 every worker wrote
// the package-wide packageCaptureModeBoxIdents, and a multi-file package crashed the converter with `fatal error:
// concurrent map writes` in about 1 of 10 conversions (G's closure-capture hunt, 12 files). These tests convert a
// 12-file package whose every function boxes a named slice for a pointer-method value — the local, parameter, named
// result and receiver arms that write the marks — and require the same bytes every time, with every box present.

const (
	escapeWorkerFiles     = 12
	escapeWorkerFuncsEach = 20
)

// writeEscapeWorkerFixture writes the module and returns its directory.
func writeEscapeWorkerFixture(t *testing.T, root string) string {
	t.Helper()

	appDir := filepath.Join(root, "app")
	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/escrace\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

type Stack []int

func (s *Stack) Push(x int) { *s = append(*s, x) }

func main() { println(f0l0(), f0p0(nil), len(f0r0()), Stack{}.F0v0()) }
`)

	for file := range escapeWorkerFiles {
		var src strings.Builder

		src.WriteString("package main\n")

		for i := range escapeWorkerFuncsEach {
			fmt.Fprintf(&src, "\nfunc f%dl%d() int { var s Stack; f := s.Push; f(%d); return len(s) }\n", file, i, i)
			fmt.Fprintf(&src, "\nfunc f%dp%d(s Stack) int { f := s.Push; f(%d); return len(s) }\n", file, i, i)
			fmt.Fprintf(&src, "\nfunc f%dr%d() (s Stack) { f := s.Push; f(%d); return }\n", file, i, i)
			fmt.Fprintf(&src, "\nfunc (s Stack) F%dv%d() int { f := s.Push; f(%d); return len(s) }\n", file, i, i)
		}

		writeModuleFile(t, filepath.Join(appDir, fmt.Sprintf("cells%02d.go", file)), src.String())
	}

	return appDir
}

// convertEscapeWorkerFixture converts the fixture into a fresh root and returns its emitted .cs files, name to text.
func convertEscapeWorkerFixture(t *testing.T, appDir, outRoot string) map[string]string {
	t.Helper()

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           outRoot,
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	pkgDir := filepath.Join(outRoot, "src", "example.com", "escrace")
	entries, err := os.ReadDir(pkgDir)

	if err != nil {
		t.Fatalf("read %s: %v", pkgDir, err)
	}

	files := map[string]string{}

	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".cs") {
			files[entry.Name()] = readGenerated(t, filepath.Join(pkgDir, entry.Name()))
		}
	}

	return files
}

func TestEscapeAnalysisWorkersConvertTheSameEveryTime(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: converts a 12-file module 20 times")
	}

	root := t.TempDir()
	appDir := writeEscapeWorkerFixture(t, root)

	// Every function's named slice is boxed for its method value: `var f = Ꮡs.Push;` once per function. A mark lost
	// to the workers would leave a function unboxed, so the count is the check that the merge kept every file's.
	wantBoxed := escapeWorkerFiles * escapeWorkerFuncsEach * 4
	var first map[string]string

	for run := range 20 {
		files := convertEscapeWorkerFixture(t, appDir, filepath.Join(root, fmt.Sprintf("out%02d", run)))
		boxed := 0

		for _, text := range files {
			boxed += strings.Count(text, "var f = Ꮡs.Push;")
		}

		if boxed != wantBoxed {
			t.Fatalf("run %d: %d of %d functions box their named slice for the method value", run, boxed, wantBoxed)
		}

		if first == nil {
			first = files
			continue
		}

		for name, text := range files {
			if first[name] != text {
				t.Fatalf("run %d: %s differs from run 0's", run, name)
			}
		}

		if len(files) != len(first) {
			t.Fatalf("run %d: %d files, run 0 had %d", run, len(files), len(first))
		}
	}
}

// TestEscapeAnalysisWorkersUnderRaceDetector builds the converter with -race where the toolchain can (cgo and a C
// compiler, as on a Linux runner) and converts the 12-file fixture with it; any race report fails. It skips
// elsewhere, except on a hosted linux runner, where a missing toolchain fails it.
func TestEscapeAnalysisWorkersUnderRaceDetector(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: builds the converter with -race")
	}

	goEnv := func(name string) string {
		out, err := exec.Command("go", "env", name).Output()

		if err != nil {
			return ""
		}

		return strings.TrimSpace(string(out))
	}

	// A hosted linux runner has cgo and gcc, and its go-test leg runs without -v, so a skip there would read as a
	// pass on the one leg that runs this test (P3's NIT on F1). There a missing toolchain fails instead.
	skip := func(reason string) {
		t.Helper()

		if os.Getenv("GITHUB_ACTIONS") != "" && runtime.GOOS == "linux" {
			t.Fatalf("%s, on a hosted linux runner, where this test must run", reason)
		}

		t.Skip(reason)
	}

	if goEnv("CGO_ENABLED") != "1" {
		skip("the race detector needs cgo, which is off here")
	}

	if cc := strings.Fields(goEnv("CC")); len(cc) == 0 {
		skip("the race detector needs a C compiler; go env CC is empty")
	} else if _, err := exec.LookPath(cc[0]); err != nil {
		skip(fmt.Sprintf("the race detector needs a C compiler; %s is not on PATH", cc[0]))
	}

	root := t.TempDir()
	appDir := writeEscapeWorkerFixture(t, root)
	converter := filepath.Join(root, "go2cs-race")

	if runtime.GOOS == "windows" {
		converter += ".exe"
	}

	build := exec.Command("go", "build", "-race", "-o", converter, ".")

	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build -race: %v\n%s", err, out)
	}

	go2csPath, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	for run := range 3 {
		outDir := filepath.Join(root, fmt.Sprintf("out%d", run))
		convert := exec.Command(converter, "-go2cspath", go2csPath, appDir, outDir)
		convert.Env = append(os.Environ(), "GORACE=halt_on_error=1")
		out, err := convert.CombinedOutput()

		if bytes.Contains(out, []byte("WARNING: DATA RACE")) {
			t.Fatalf("run %d: the race detector reported a race:\n%s", run, firstLines(string(out), 60))
		}

		if err != nil {
			t.Fatalf("run %d: conversion failed: %v\n%s", run, err, firstLines(string(out), 60))
		}
	}
}
