// portableFiles_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

const portableAsm = "#include \"textflag.h\"\n\nTEXT ·count(SB), NOSPLIT, $0-32\n\tRET\n"

// portableFixture is an app and a dependency beside it whose assembly only the architecture gates. The dependency's
// bits package declares count in assembly for amd64 and in Go, through a package the amd64 files never import, for
// every other processor; the package above it picks its engine by architecture and holds no assembly itself.
func portableFixture() map[string]string {
	return map[string]string{
		"app/go.mod":  "module example.com/app\n\ngo 1.23\n\nrequire example.com/asmlib v0.0.0\n\nreplace example.com/asmlib => ../asmlib\n",
		"app/main.go": "package main\n\nimport \"example.com/asmlib\"\n\nfunc main() { println(asmlib.Engine(), asmlib.Count(7)) }\n",

		"asmlib/go.mod":           "module example.com/asmlib\n\ngo 1.23\n",
		"asmlib/lib.go":           "package asmlib\n\nimport \"example.com/asmlib/internal/bits\"\n\nfunc Count(x uint64) int {\n\tvar w [2]uint64\n\tbits.Fill(&w, x)\n\treturn bits.Count(w[:1])\n}\n",
		"asmlib/engine_amd64.go":  "package asmlib\n\nfunc Engine() string { return \"machine code\" }\n",
		"asmlib/engine_others.go": "//go:build !amd64\n\npackage asmlib\n\nfunc Engine() string { return \"interpreter\" }\n",

		"asmlib/internal/bits/bits.go":         "package bits\n\n// Count counts.\nfunc Count(words []uint64) (n int) { return count(words) }\n",
		"asmlib/internal/bits/count_amd64.go":  "package bits\n\nimport \"example.com/asmlib/internal/cpu\"\n\nvar fast = cpu.Fast\n\nfunc count(words []uint64) (n int)\n\n// Fill fills.\nfunc Fill(dst *[2]uint64, x uint64)\n",
		"asmlib/internal/bits/count_amd64.s":   portableAsm,
		"asmlib/internal/bits/count_others.go": "//go:build !amd64\n\npackage bits\n\nimport \"example.com/asmlib/internal/slow\"\n\nfunc count(w []uint64) (n int) {\n\tfor _, x := range w {\n\t\tn += slow.One(x)\n\t}\n\treturn\n}\n\n// Fill fills.\nfunc Fill(dst *[2]uint64, x uint64) { dst[0], dst[1] = x, x }\n",
		"asmlib/internal/cpu/cpu.go":           "package cpu\n\nvar Fast = detect()\n\nfunc detect() bool { return true }\n",
		"asmlib/internal/slow/slow.go":         "package slow\n\nimport \"math/bits\"\n\nvar ones = bits.OnesCount64\n\nfunc init() { ones(1) }\n\nfunc One(x uint64) int { return ones(x) }\n",
	}
}

// convertPortableFixture converts app/ of the files for linux/amd64 and answers the output root, what the run printed
// and what it warned.
func convertPortableFixture(t *testing.T, files map[string]string, change ...func(*Options)) (out string, stdout string, stderr string) {
	t.Helper()
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()

	for name, content := range files {
		writeModuleFile(t, filepath.Join(root, filepath.FromSlash(name)), content)
	}

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		portableModuleFiles: true,
		targetPlatform:      "linux/amd64",
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	for _, apply := range change {
		apply(&options)
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	var convertErr error

	stdout = captureRecurseTagStdout(t, func() {
		stderr = captureStderr(t, func() { convertErr = NewModuleConverter(options).ConvertModule(filepath.Join(root, "app")) })
	})

	if convertErr != nil {
		t.Fatalf("ConvertModule: %v\n%s", convertErr, stderr)
	}

	return options.go2csPath, stdout, stderr
}

func converted(out string, path ...string) bool {
	_, err := os.Stat(filepath.Join(append([]string{out}, path...)...))
	return err == nil
}

func TestModuleAssemblyGivesWayToPortableFiles(t *testing.T) {
	out, stdout, stderr := convertPortableFixture(t, portableFixture())
	lib := filepath.Join(out, "pkg", "example.com", "asmlib")

	if !converted(lib, "internal", "bits", "count_others.cs") || converted(lib, "internal", "bits", "count_amd64.cs") {
		t.Errorf("bits must convert from count_others.go alone")
	}

	// The choice is the module's: the engine package holds no assembly.
	if !converted(lib, "engine_others.cs") || converted(lib, "engine_amd64.cs") {
		t.Errorf("the package above the assembly must take its portable file too")
	}

	// Only the portable file imports slow, so the closure's own load never had it.
	if !converted(lib, "internal", "slow", "slow.cs") {
		t.Errorf("a package only the portable files import must convert")
	}

	// Only the target's file imports cpu, so no package above may start it either.
	if converted(lib, "internal", "cpu", "cpu.cs") {
		t.Errorf("a package only the replaced files import must not convert")
	}

	if start := readGenerated(t, filepath.Join(out, "src", "example.com", "app", "package_init.cs")); !strings.Contains(start, "slow_package") || strings.Contains(start, "cpu_package") {
		t.Errorf("the app must start the packages its closure holds and no other:\n%s", start)
	}

	if strings.Contains(stderr, diagnosticAsmStubUnforwarded) {
		t.Errorf("no stub may stay:\n%s", stderr)
	}

	if want := "Module example.com/asmlib: its portable Go files convert in place of its assembly: example.com/asmlib/internal/bits (Fill, count)"; !strings.Contains(stdout, want) {
		t.Errorf("the run must say %q:\n%s", want, stdout)
	}
}

// A module only the app's tests import is read for its portable files too, and what those import converts with it; the
// tests that go with the app's own portable files are the ones that count.
func TestTestOnlyModuleGivesWayToPortableFiles(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: loads the fixture module via go/packages")
	}

	files := portableFixture()
	files["app/main.go"] = "package main\n\nfunc main() { println(half(4)) }\n"
	files["app/half_amd64.go"] = "package main\n\nfunc half(x uint64) uint64\n"
	files["app/half_amd64.s"] = strings.ReplaceAll(portableAsm, "count", "half")
	files["app/half_others.go"] = "//go:build !amd64\n\npackage main\n\nfunc half(x uint64) uint64 { return x / 2 }\n"
	files["app/half_others_test.go"] = "//go:build !amd64\n\npackage main\n\nimport (\n\t\"testing\"\n\n\t\"example.com/asmlib\"\n)\n\n" +
		"func TestHalf(t *testing.T) {\n\tif half(4) != 2 || asmlib.Count(7) != 3 {\n\t\tt.Fatal()\n\t}\n}\n"

	root := t.TempDir()

	for name, content := range files {
		writeModuleFile(t, filepath.Join(root, filepath.FromSlash(name)), content)
	}

	options := Options{goRoot: build.Default.GOROOT, goPath: build.Default.GOPATH, go2csPath: filepath.Join(root, "runtime"),
		recurseOutputRoot: filepath.Join(root, "out"), recurse: true, portableModuleFiles: true, targetPlatform: "linux/amd64", indentSpaces: 4}

	if options.goRoot == "" {
		options.goRoot = runtime.GOROOT()
	}

	build.Default.GOROOT = options.goRoot
	converter := NewModuleConverter(options)
	converter.includeTestClosure = true

	var err error
	stdout := captureRecurseTagStdout(t, func() { err = converter.ConvertModule(filepath.Join(root, "app")) })

	if err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	for _, pkgPath := range []string{"example.com/app", "example.com/asmlib/internal/bits", "example.com/asmlib"} {
		if converter.options.portableFiles[pkgPath] == nil {
			t.Errorf("%s must convert from its portable files:\n%s", pkgPath, stdout)
		}
	}

	if !converter.graph.Contains("example.com/asmlib/internal/slow") {
		t.Errorf("a package only a test module's portable files import must convert")
	}
}

// -module-safe-tag=false asks for the files a plain go build selects.
func TestModuleAssemblyStaysWhenAskedTo(t *testing.T) {
	out, stdout, stderr := convertPortableFixture(t, portableFixture(), func(options *Options) { options.portableModuleFiles = false })

	if !converted(out, "pkg", "example.com", "asmlib", "internal", "bits", "count_amd64.cs") {
		t.Errorf("the target's own file must convert")
	}

	if strings.Contains(stdout, "portable Go files") || !strings.Contains(stderr, diagnosticAsmStubUnforwarded) {
		t.Errorf("the stub must stay and be named:\n%s\n%s", stdout, stderr)
	}
}

func TestModuleAssemblyStaysWherePortableFilesDiffer(t *testing.T) {
	for _, test := range []struct {
		name, path, content, says string
	}{
		{"an exported constant", "asmlib/internal/bits/width_others.go", "//go:build !amd64\n\npackage bits\n\nconst Width = 1\n", "its portable files change constant Width"},
		{"an exported name missing", "asmlib/internal/bits/width_others.go", "//go:build !amd64\n\npackage bits\n", "its portable files do not declare Width"},
		{"a function missing", "asmlib/internal/bits/count_others.go", "//go:build !amd64\n\npackage bits\n", "undefined: count"},
		{"a stub that stays", "asmlib/internal/bits/count_others.go", "//go:build !amd64\n\npackage bits\n\nfunc count(words []uint64) (n int)\n", "its portable files have no Go body for count either"},
	} {
		t.Run(test.name, func(t *testing.T) {
			files := portableFixture()
			files["asmlib/internal/bits/width_amd64.go"] = "package bits\n\nconst Width = 4\n"
			files["asmlib/internal/bits/width_others.go"] = "//go:build !amd64\n\npackage bits\n\nconst Width = 4\n"
			files[test.path] = test.content
			out, stdout, stderr := convertPortableFixture(t, files)
			lib := filepath.Join(out, "pkg", "example.com", "asmlib")

			if !converted(lib, "internal", "bits", "count_amd64.cs") || !converted(lib, "engine_amd64.cs") {
				t.Errorf("the module must keep the target's own files")
			}

			if converted(lib, "internal", "slow") {
				t.Errorf("a package only the refused files import must not convert")
			}

			if !strings.Contains(stderr, "example.com/asmlib/internal/bits.count has no Go body") {
				t.Errorf("the stub must be named:\n%s", stderr)
			}

			if !strings.Contains(stdout, "Module example.com/asmlib: example.com/asmlib/internal/bits keeps the target's own files: ") || !strings.Contains(stdout, test.says) {
				t.Errorf("the run must say why (%s):\n%s", test.says, stdout)
			}
		})
	}
}

// A module whose processor-specific files leave no stub converts from the target's files, as before.
func TestModuleWithoutStubsKeepsItsFiles(t *testing.T) {
	files := portableFixture()
	files["asmlib/internal/bits/count_amd64.go"] = "package bits\n\nfunc count(words []uint64) (n int) { return len(words) }\n\nfunc Fill(dst *[2]uint64, x uint64) { dst[0] = x }\n"
	files["asmlib/internal/bits/count_amd64.s"] = strings.ReplaceAll(portableAsm, "count", "unused")
	out, stdout, _ := convertPortableFixture(t, files)
	lib := filepath.Join(out, "pkg", "example.com", "asmlib")

	if !converted(lib, "internal", "bits", "count_amd64.cs") || !converted(lib, "engine_amd64.cs") || strings.Contains(stdout, "Module example.com/asmlib") {
		t.Errorf("a module without stubs must not change:\n%s", stdout)
	}
}

func TestExportedDifference(t *testing.T) {
	check := func(source string) *types.Package {
		t.Helper()
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "p.go", "package p\n\n"+source, 0)

		if err != nil {
			t.Fatal(err)
		}

		pkg, err := (&types.Config{Importer: importer.Default()}).Check("example.com/p", fset, []*ast.File{file}, nil)

		if err != nil {
			t.Fatal(err)
		}

		return pkg
	}

	for _, test := range []struct{ name, target, portable, want string }{
		{"parameter names", "func F(a, b int) (n int) { return }", "func F(x, y int) int { return 0 }", ""},
		{"parameter names of a field", "type T struct { F func(a int) }", "type T struct { F func(b int) }", ""},
		{"a new exported name", "func F() {}", "func F() {}\nfunc G() {}", ""},
		{"an unexported function", "func f() {}", "", ""},
		{"a name missing", "func F() {}\nvar V int", "func F() {}", "V"},
		{"a function turned into a variable", "func F() {}", "var F = func() {}", "F"},
		{"a signature", "func F(int) {}", "func F(int64) {}", "F"},
		{"a constant", "const C = 1", "const C = 2", "constant C"},
		{"an unexported field", "type T struct { a int }", "type T struct { a, b int }", "type T"},
		{"a method", "type T struct{}\nfunc (*T) M() {}", "type T struct{}", "the methods of T"},
		{"a method's signature", "type T struct{}\nfunc (T) M() {}", "type T struct{}\nfunc (T) M() int { return 0 }", "example.com/p.T.M"},
		{"an unexported type behind a variable", "type t struct { a int }\nvar V *t", "type t struct { a string }\nvar V *t", "type t"},
		{"an unexported type nobody reaches", "type t struct { a int }", "type t struct { a string }", ""},
		{"a type that names itself", "type T struct { next *T }", "type T struct { next *T }", ""},
	} {
		got := exportedDifference(check(test.target), check(test.portable))

		// A value and a pointer method set both lack the method; either name will do.
		if got != test.want && strings.TrimPrefix(got, "*") != test.want {
			t.Errorf("%s: got %q, want %q", test.name, got, test.want)
		}
	}
}

func TestWithoutBuildConstraint(t *testing.T) {
	source := "// Copyright\n\n//go:build !amd64\r\n// +build !amd64\n\npackage p\n\n//go:build stays\n"
	want := "// Copyright\n\n//go:build go1.1\r\n//\n\npackage p\n\n//go:build stays\n"

	if got := string(withoutBuildConstraint([]byte(source))); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// The main module's tests load and run with the same files: the target's own go, its assembly with them.
func TestPortableOverlayOfTheMainModule(t *testing.T) {
	isolateConverterPathGlobals(t)
	root := t.TempDir()

	for name, content := range portableFixture() {
		writeModuleFile(t, filepath.Join(root, filepath.FromSlash(name)), content)
	}

	bits := filepath.Join(root, "asmlib", "internal", "bits")
	writeModuleFile(t, filepath.Join(bits, "count_amd64_test.go"), "package bits\n")
	options := Options{
		targetPlatform: "linux/amd64",
		mainModuleDir:  filepath.Join(root, "asmlib"),
		mainModulePath: "example.com/asmlib",
		portableFiles: map[string]*portableSelection{
			"example.com/asmlib/internal/bits": {pkgPath: "example.com/asmlib/internal/bits", dir: bits},
			"example.com/other":                {pkgPath: "example.com/other", dir: filepath.Join(root, "app")},
		},
	}

	overlay, err := portableOverlay(options)

	if err != nil {
		t.Fatal(err)
	}

	var names []string

	for path, content := range overlay {
		names = append(names, filepath.Base(path))

		if removed := strings.Contains(path, "_amd64"); removed != (content == nil) {
			t.Errorf("%s: %q", path, content)
		}
	}

	slices.Sort(names)

	if want := []string{"count_amd64.go", "count_amd64.s", "count_amd64_test.go", "count_others.go"}; !slices.Equal(names, want) {
		t.Errorf("got %v, want %v", names, want)
	}
}
