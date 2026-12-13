// droppedFiles_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"errors"
	"go/build"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A file the converter fails on (droppedFiles.go): the run fails at its end, naming the file, where it used to exit 0.

// TestDroppedFileFailsTheRunAndNamesTheFile converts a two-file package with the visit of one file faulting, as a
// visitor panic would. The other file is written, the faulted one is not, and the run's closing check returns the
// GO2CS2008 error naming it, then clears, so the next run starts clean. Red before droppedFiles.go: the recover
// printed a warning and the run had nothing to fail on.
func TestDroppedFileFailsTheRunAndNamesTheFile(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	takeDroppedFiles()
	t.Cleanup(func() { takeDroppedFiles(); visitFileFaultHook = nil })

	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/dropped\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "kept.go"), "package lib\n\nfunc Kept() int { return 1 }\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "faulted.go"), "package lib\n\nfunc Faulted() int { return 2 }\n")

	visitFileFaultHook = func(filePath string) {
		if filepath.Base(filePath) == "faulted.go" {
			panic("planted visitor fault")
		}
	}

	out := filepath.Join(root, "out")
	options := Options{
		goRoot:              build.Default.GOROOT,
		goPath:              build.Default.GOPATH,
		go2csPath:           out,
		recurse:             true,
		targetPlatform:      "linux/amd64",
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	if options.goRoot == "" {
		options.goRoot = runtime.GOROOT()
	}

	build.Default.GOROOT = options.goRoot

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	libDir := filepath.Join(out, "src", "example.com", "dropped", "lib")

	if _, err := os.Stat(filepath.Join(libDir, "kept.cs")); err != nil {
		t.Errorf("the file that converted is written: %v", err)
	}

	if _, err := os.Stat(filepath.Join(libDir, "faulted.cs")); !os.IsNotExist(err) {
		t.Errorf("the faulted file is not written (stat: %v)", err)
	}

	err := droppedFileError()

	if err == nil {
		t.Fatal("a run that dropped a file fails; droppedFileError returned nil")
	}

	message := err.Error()

	for _, want := range []string{diagnosticFileDropped, "1 file", "faulted.go (.cs): planted visitor fault"} {
		if !strings.Contains(message, want) {
			t.Errorf("the error names %q:\n%s", want, message)
		}
	}

	if strings.Contains(message, "kept.go") {
		t.Errorf("the error names only the dropped file:\n%s", message)
	}

	if err := droppedFileError(); err != nil {
		t.Errorf("the record is cleared once read; a second read returned:\n%v", err)
	}
}

// TestDroppedFileReportsEachKind holds the text of the two kinds: a .cs that was not written, and a hand-owned file
// whose `.cs.auto` review sibling was not, whose package-wide records may still be incomplete.
func TestDroppedFileReportsEachKind(t *testing.T) {
	takeDroppedFiles()
	t.Cleanup(func() { takeDroppedFiles() })

	recordDroppedFile(filepath.Join("pkg", "a.go"), "boom", false)
	recordDroppedFile(filepath.Join("pkg", "b.go"), "bang", true)

	message := droppedFileError().Error()

	for _, want := range []string{"2 files", "pkg/a.go (.cs): boom", "pkg/b.go (.cs.auto review sibling): bang"} {
		if !strings.Contains(message, want) {
			t.Errorf("the error names %q:\n%s", want, message)
		}
	}

	if text := (droppedFile{reason: "x", sibling: true}).text(); !strings.Contains(text, "may be incomplete") {
		t.Errorf("a sibling's diagnostic says the package-wide records may be incomplete: %q", text)
	}
}

// TestWarnCannotDowngradeADroppedFile: -warn downgrades only a code whose sites fail loud, and a dropped file does
// not, so naming it is a usage error that says why.
func TestWarnCannotDowngradeADroppedFile(t *testing.T) {
	_, err := parseWarnCodes(diagnosticFileDropped)

	if err == nil || !strings.Contains(err.Error(), "cannot downgrade "+diagnosticFileDropped) || !strings.Contains(err.Error(), "not loud") {
		t.Fatalf("-warn %s is refused with its reason; got %v", diagnosticFileDropped, err)
	}
}

// TestDroppedReviewSiblingFailsTheRun covers the two paths that convert a hand-owned file into its `.cs.auto` review
// sibling: a package with one hand-owned file (the per-file loop), and a fully hand-owned package
// (emitAutoConversionSiblings). A faulted visit there loses the sibling and may lose the package-wide records the
// visit feeds, so it fails the run too, named as a sibling.
func TestDroppedReviewSiblingFailsTheRun(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: loads the fixture package via go/packages")
	}

	takeDroppedFiles()
	t.Cleanup(func() { takeDroppedFiles(); visitFileFaultHook = nil })

	handOwn := func(t *testing.T, outDir string, names ...string) {
		t.Helper()

		for _, name := range names {
			writeModuleFile(t, filepath.Join(outDir, name+".cs"), "// "+name+".cs - hand-owned\n[module: go.GoManualConversion]\n\nnamespace go;\n")
		}
	}

	for _, c := range []struct {
		name     string
		handOwns []string
	}{
		{"one hand-owned file", []string{"b"}},
		{"fully hand-owned package", []string{"a", "b"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			pkgDir, outDir, options := incrementalFixture(t)

			visitFileFaultHook = nil

			if err := processConversion(pkgDir, true, outDir, options); err != nil {
				t.Fatalf("first conversion: %v", err)
			}

			if err := droppedFileError(); err != nil {
				t.Fatalf("the unfaulted conversion drops nothing; got:\n%v", err)
			}

			handOwn(t, outDir, c.handOwns...)

			visitFileFaultHook = func(filePath string) {
				if filepath.Base(filePath) == "b.go" {
					panic("planted sibling fault")
				}
			}

			if err := processConversion(pkgDir, true, outDir, options); err != nil {
				t.Fatalf("faulted conversion: %v", err)
			}

			if _, err := os.Stat(filepath.Join(outDir, "b.cs.auto")); !os.IsNotExist(err) {
				t.Errorf("the faulted file's review sibling is not written (stat: %v)", err)
			}

			err := droppedFileError()

			if err == nil || !strings.Contains(err.Error(), "b.go (.cs.auto review sibling): planted sibling fault") {
				t.Fatalf("the run fails naming b.go's review sibling; got:\n%v", err)
			}
		})
	}
}

// TestUnwritableSourceFailsThePackage converts a two-file package whose blocked.cs is already on disk, read-only and
// holding other text, so the conversion's write of it fails as it does on a full disk. The package must fail: the
// file on disk is not this conversion's, so counting the package converted is a false success that a two-seeded
// footprint reads as "no difference" (COORD, 2026-12-10, after STDLIB-FAILED-PACKAGE-EXIT). Red before the fix: the
// write error was only logged, the run returned nil, and -stdlib counted the package converted.
func TestUnwritableSourceFailsThePackage(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/unwritable\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "kept.go"), "package lib\n\nfunc Kept() int { return 1 }\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "blocked.go"), "package lib\n\nfunc Blocked() int { return 2 }\n")

	out := filepath.Join(root, "out")
	blocked := filepath.Join(out, "src", "example.com", "unwritable", "lib", "blocked.cs")
	stale := "// an earlier conversion's file, which this run cannot replace\n"
	writeModuleFile(t, blocked, stale)

	if err := os.Chmod(blocked, 0o444); err != nil {
		t.Fatalf("chmod: %v", err)
	}

	// Registered after TempDir, so it runs first: Windows will not delete a read-only file.
	t.Cleanup(func() { os.Chmod(blocked, 0o644) })

	if probe, err := os.OpenFile(blocked, os.O_WRONLY, 0); err == nil {
		probe.Close()
		t.Skip("this user can write a read-only file (root on unix), so the planted write failure cannot happen here")
	}

	options := Options{
		goRoot:              build.Default.GOROOT,
		goPath:              build.Default.GOPATH,
		go2csPath:           out,
		recurse:             true,
		targetPlatform:      "linux/amd64",
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	if options.goRoot == "" {
		options.goRoot = runtime.GOROOT()
	}

	build.Default.GOROOT = options.goRoot

	err := NewModuleConverter(options).ConvertModule(appDir)

	if err == nil || !strings.Contains(err.Error(), "example.com/unwritable/lib") {
		t.Fatalf("ConvertModule = %v, want the package that could not write blocked.cs named as failed", err)
	}

	if contents, readErr := os.ReadFile(blocked); readErr != nil || string(contents) != stale {
		t.Errorf("blocked.cs = %q (%v), want the earlier file left as it was", contents, readErr)
	}
}

// TestUnwritablePackageMetadataFailsThePackage covers the package's own metadata files, as the test above covers its
// converted sources. package_info.cs carries the package's GoImplement, GoFieldAccess and GoTypeOps records, and
// .editorconfig its warning entries; when either cannot be read back or written, the package did not convert, and it
// fails the way any failed package does, so -stdlib lists it and the run goes on to the next. Red before
// (STDLIB-WRITE-ERROR-2, COORD 2026-12-10): package_info.cs's failure was log.Fatal, which ended the whole run before
// -stdlib's failed_packages.txt and its last steps, and .editorconfig's was a warning, with the package counted converted.
// The same holds for the project file, on both the normal and the hand-owned path, for package_init.cs, and for an
// output file the hand-own marker check cannot read, and for the project icon, the package's first write: each was
// log.Fatal (STDLIB-WRITE-ERROR-3, P3's SHOULD-FIX 1 on e03ca79b7c and on 3ece0feaac, ruled by COORD 2026-12-11).
func TestUnwritablePackageMetadataFailsThePackage(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	// Another package's package_info.cs, so the writer replaces it from the template (packageInfoBelongsHere) and the
	// write is what fails.
	readOnly := func(t *testing.T, path string) {
		writeModuleFile(t, path, "[GoPackage(\"elsewhere\")] // a file this run cannot replace\n")

		if err := os.Chmod(path, 0o444); err != nil {
			t.Fatalf("chmod: %v", err)
		}

		// Registered after TempDir, so it runs first: Windows will not delete a read-only file.
		t.Cleanup(func() { os.Chmod(path, 0o644) })

		if probe, err := os.OpenFile(path, os.O_WRONLY, 0); err == nil {
			probe.Close()
			t.Skip("this user can write a read-only file (root on unix), so the planted write failure cannot happen here")
		}
	}

	directory := func(t *testing.T, path string) {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
	}

	const projectFile = "example.com.metadata.lib.csproj"

	for _, test := range []struct {
		name   string
		file   string
		plant  func(t *testing.T, path string)
		source string // appended to lib.go
		hand   bool   // lib.cs is hand-owned, so the package converts on the hand-owned path
	}{
		{"package_info.cs read-only", PackageInfoFileName, readOnly, "", false},
		{"package_info.cs a directory", PackageInfoFileName, directory, "", false},
		{".editorconfig a directory", warningEntriesFileName, directory, "", false},
		{".csproj a directory", projectFile, directory, "", false},
		{"hand-owned package's .csproj a directory", projectFile, directory, "", true},
		{"package_init.cs a directory", PackageInitFileName, directory, "\nvar counter = 1\n\nfunc init() { counter++ }\n", false},
		{"lib.cs a directory, so the hand-own marker check cannot read it", "lib.cs", directory, "", false},
		{"go2cs.ico a directory, the package's first write", "go2cs.ico", directory, "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			isolateConverterPathGlobals(t)

			root := t.TempDir()
			appDir := filepath.Join(root, "app")
			writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/metadata\n\ngo 1.23\n")
			writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), "package lib\n\nfunc Lib() int { return 1 }\n"+test.source)

			out := filepath.Join(root, "out")
			libOut := filepath.Join(out, "src", "example.com", "metadata", "lib")

			if test.hand {
				writeModuleFile(t, filepath.Join(libOut, "lib.cs"), "[module: GoManualConversion]\nnamespace go;\n")
			}

			test.plant(t, filepath.Join(libOut, test.file))

			options := Options{
				goRoot:              build.Default.GOROOT,
				goPath:              build.Default.GOPATH,
				go2csPath:           out,
				recurse:             true,
				targetPlatform:      "linux/amd64",
				indentSpaces:        4,
				preferVarDecl:       true,
				useChannelOperators: true,
			}

			if options.goRoot == "" {
				options.goRoot = runtime.GOROOT()
			}

			build.Default.GOROOT = options.goRoot

			err := NewModuleConverter(options).ConvertModule(appDir)

			if err == nil || !strings.Contains(err.Error(), "example.com/metadata/lib") {
				t.Fatalf("ConvertModule = %v, want the package whose %s could not be written named as failed", err, test.file)
			}

			// The hand-owned path writes the review sibling before its project file, so the sibling is what shows the
			// planted failure was met on that path rather than the normal one.
			if test.hand {
				if _, statErr := os.Stat(filepath.Join(libOut, "lib.cs.auto")); statErr != nil {
					t.Errorf("the hand-owned path writes lib.cs.auto before the project file: %v", statErr)
				}
			}
		})
	}
}

// TestUnwritableTestMetadataFailsTheTestConversion pins the -tests writers STDLIB-WRITE-ERROR-2 cured (P3's NIT 2 on
// e03ca79b7c): a package with an internal test bridge (export_test.go, used by an external test) writes
// package_info_internal_test.cs through convertTestVariants and the whitebox writer. When that file cannot be read
// back, the package's tests did not convert, and -tests -recurse names the package and finishes. Red at 604a3c3066,
// where writePackageInfoFile's read failure was log.Fatal and ended the process. Driven with -test-action convert,
// which needs no .NET build.
func TestUnwritableTestMetadataFailsTheTestConversion(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/metadata\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), "package lib\n\nfunc Lib() int { return 1 }\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "export_test.go"), "package lib\n\nvar Hidden = hidden\n\nfunc hidden() int { return 2 }\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "ext_test.go"), "package lib_test\n\nimport (\n\t\"testing\"\n\n\t\"example.com/metadata/lib\"\n)\n\nfunc TestHidden(t *testing.T) {\n\tif lib.Hidden() != 2 {\n\t\tt.Fatal(lib.Hidden())\n\t}\n}\n")

	out := filepath.Join(root, "out")
	blocked := filepath.Join(out, "src", "example.com", "metadata", "lib", internalTestPackageInfoFileName)

	if err := os.MkdirAll(filepath.Join(blocked, "keep"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	options := Options{
		goRoot:              build.Default.GOROOT,
		goPath:              build.Default.GOPATH,
		go2csPath:           out,
		targetPlatform:      "linux/amd64",
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
		testAction:          "convert",
	}

	if options.goRoot == "" {
		options.goRoot = runtime.GOROOT()
	}

	build.Default.GOROOT = options.goRoot

	err := runModuleTests(appDir, out, options, "")

	if err == nil {
		t.Fatal("runModuleTests = nil, want the package whose test metadata could not be read back named as failed")
	}

	for _, want := range []string{"example.com/metadata/lib: conversion failed", internalTestPackageInfoFileName} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error names %q:\n%v", want, err)
		}
	}
}

// TestUnwritableSourceFailsTheTestClosureRun is the same planted write failure under -tests -recurse. Its phase A
// converts the module's closure with includeTestClosure, which lets a package that did not load or panicked go by
// (ruled out of scope there: phase B decides). A package that could not write its output is different: its stale .cs
// would be built and tested in phase B as though it converted, and the run could exit 0 (P3's NIT on 604a3c3066,
// ruled by COORD 2026-12-10). So phase A's error must name it and must not be the refusal-only error that phase B
// goes on past (moduleTestsDriver.go). Driven as moduleTestsDriver configures phase A; phase B needs a .NET build.
func TestUnwritableSourceFailsTheTestClosureRun(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")
	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/closure\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "lib", "lib.go"), "package lib\n\nfunc Lib() int { return 1 }\n")

	out := filepath.Join(root, "out")
	blocked := filepath.Join(out, "src", "example.com", "closure", "lib", "lib.cs")
	writeModuleFile(t, blocked, "// an earlier conversion's file, which this run cannot replace\n")

	if err := os.Chmod(blocked, 0o444); err != nil {
		t.Fatalf("chmod: %v", err)
	}

	// Registered after TempDir, so it runs first: Windows will not delete a read-only file.
	t.Cleanup(func() { os.Chmod(blocked, 0o644) })

	if probe, err := os.OpenFile(blocked, os.O_WRONLY, 0); err == nil {
		probe.Close()
		t.Skip("this user can write a read-only file (root on unix), so the planted write failure cannot happen here")
	}

	options := Options{
		goRoot:              build.Default.GOROOT,
		goPath:              build.Default.GOPATH,
		go2csPath:           out,
		recurse:             true,
		targetPlatform:      "linux/amd64",
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	if options.goRoot == "" {
		options.goRoot = runtime.GOROOT()
	}

	build.Default.GOROOT = options.goRoot

	converter := NewModuleConverter(options)
	converter.includeTestClosure = true
	err := converter.ConvertModule(appDir)

	var refusal *refusalError

	if err == nil || errors.As(err, &refusal) || !strings.Contains(err.Error(), "example.com/closure/lib") {
		t.Fatalf("phase A = %v, want an error that names example.com/closure/lib and is not refusal-only", err)
	}
}
