// portableFiles_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"go/version"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

// TestMain lets the test binary be the go/packages driver a load of portable packages runs, as main does.
func TestMain(m *testing.M) {
	if exchange := os.Getenv(packagesDriverVariable); exchange != "" {
		os.Exit(runPackagesDriver(exchange, os.Args[1:], os.Stdin, os.Stdout))
	}

	os.Exit(m.Run())
}

// portableFixture is a program and the module it uses, one package per case. The assembly is never built: only the file
// names and the Go declarations are read.
var portableFixture = map[string]string{
	"prog/go.mod": "module example.test/prog\n\ngo 1.24\n\nrequire example.test/dep v0.1.0\n\nreplace example.test/dep => ../dep\n",
	"prog/main.go": `package main

import (
	"example.test/dep/complete"
	"example.test/dep/fewer"
	"example.test/dep/gotsc"
	"example.test/dep/lacking"
	"example.test/dep/numbers"
	"example.test/dep/pagesize"
	"example.test/dep/partial"
	"example.test/dep/refused"
	"example.test/dep/tsc"
	"example.test/dep/unsupported"
)

func main() {
	println(complete.Count(7), fewer.One(), gotsc.BenchStart(), lacking.Extra(), numbers.Call(), pagesize.Pages(1), partial.Two())
	println(refused.Open() != nil, tsc.Now(), unsupported.Fast())
}
`,
	"dep/go.mod": "module example.test/dep\n\ngo 1.18\n",

	// Every rule holds, and the portable file imports a package nothing else in the program does.
	"dep/complete/count.go": `package complete

const Width = width

type Pad [width]byte

// Loops keeps one variable for the whole loop: the module's go line is older than 1.22.
func Loops() (all []func() int) {
	for i := 0; i < 3; i++ {
		all = append(all, func() int { return i })
	}

	return all
}
`,
	"dep/complete/count_ARCH.go":  "package complete\n\nconst width = 64\n\nfunc Count(x uint64) int\n",
	"dep/complete/count_ARCH.s":   "TEXT ·Count(SB), $0-16\n\tRET\n",
	"dep/complete/count_other.go": "//go:build !ARCH\n\npackage complete\n\nimport \"go/version\"\n\nconst width = 32\n\nfunc Count(x uint64) int {\n\tif version.IsValid(\"go1\") {\n\t\tx++\n\t}\n\n\treturn int(x)\n}\n",

	// The portable choice only leaves a file out, and a name the program does not use with it.
	"dep/fewer/fewer.go":    "package fewer\n\nfunc One() int { return 1 }\n",
	"dep/fewer/pid_ARCH.go": "package fewer\n\nfunc Pid() int\n",
	"dep/fewer/pid_ARCH.s":  "TEXT ·Pid(SB), $0-8\n\tRET\n",

	// Rule 1: the portable file has one of the two functions only.
	"dep/partial/partial.go":       "package partial\n\nfunc Two() int { return one() + two() }\n\nfunc one() int\n",
	"dep/partial/two_ARCH.go":      "package partial\n\nfunc two() int\n",
	"dep/partial/partial_ARCH.s":   "TEXT ·one(SB), $0-8\n\tRET\n",
	"dep/partial/two_other.go":     "//go:build !ARCH\n\npackage partial\n\nfunc two() int { return 2 }\n",
	"dep/lacking/lacking_ARCH.go":  "package lacking\n\nfunc Extra() int\n\nfunc sum() int\n",
	"dep/lacking/lacking_ARCH.s":   "TEXT ·Extra(SB), $0-8\n\tRET\n",
	"dep/lacking/lacking_other.go": "//go:build !ARCH\n\npackage lacking\n\nfunc sum() int { return 1 }\n",

	// Rule 3: a table of another machine's call numbers, and its page size.
	"dep/numbers/numbers.go":            "package numbers\n\nfunc Call() int { return raw(SYS_OPEN) }\n",
	"dep/numbers/raw_ARCH.go":           "package numbers\n\nfunc raw(n int) int\n",
	"dep/numbers/raw_ARCH.s":            "TEXT ·raw(SB), $0-16\n\tRET\n",
	"dep/numbers/raw_other.go":          "//go:build !ARCH\n\npackage numbers\n\nfunc raw(n int) int { return n }\n",
	"dep/numbers/table_ARCH.go":         "package numbers\n\nconst SYS_OPEN = 2\n",
	"dep/numbers/table_mips64le.go":     "package numbers\n\nconst SYS_OPEN = 5002\n",
	"dep/pagesize/pages.go":             "package pagesize\n\nfunc Pages(n int) int { return bytes(n * physPageSize) }\n",
	"dep/pagesize/bytes_ARCH.go":        "package pagesize\n\nconst physPageSize = 4096\n\nfunc bytes(n int) int\n",
	"dep/pagesize/bytes_ARCH.s":         "TEXT ·bytes(SB), $0-16\n\tRET\n",
	"dep/pagesize/bytes_other.go":       "//go:build !ARCH\n\npackage pagesize\n\nfunc bytes(n int) int { return n }\n",
	"dep/pagesize/pagesize_mips64le.go": "package pagesize\n\nconst physPageSize = 16384\n",

	// Rule 4, in the two forms that modules publish it in (github.com/dterei/gotsc, github.com/templexxx/tsc): the
	// function itself, and one that calls it.
	"dep/gotsc/tsc_ARCH.go":  "package gotsc\n\nfunc BenchStart() uint64\n",
	"dep/gotsc/tsc_ARCH.s":   "TEXT ·BenchStart(SB), $0-8\n\tRET\n",
	"dep/gotsc/tsc_other.go": "//go:build !ARCH\n\npackage gotsc\n\nfunc BenchStart() uint64 { return 0 }\n",
	"dep/tsc/now.go":         "package tsc\n\nfunc Now() uint64 { return rdtsc() }\n",
	"dep/tsc/tsc_ARCH.go":    "package tsc\n\nfunc rdtsc() uint64\n",
	"dep/tsc/tsc_ARCH.s":     "TEXT ·rdtsc(SB), $0-8\n\tRET\n",
	"dep/tsc/tsc_other.go":   "//go:build !ARCH\n\npackage tsc\n\nfunc rdtsc() uint64 { return 0 }\n",

	// Rule 4's two answers that say "not supported": an error, and false.
	"dep/refused/open_ARCH.go":      "package refused\n\nfunc Open() error\n",
	"dep/refused/open_ARCH.s":       "TEXT ·Open(SB), $0-16\n\tRET\n",
	"dep/refused/open_other.go":     "//go:build !ARCH\n\npackage refused\n\nimport \"errors\"\n\nfunc Open() error { return errors.New(\"not supported\") }\n",
	"dep/unsupported/fast_ARCH.go":  "package unsupported\n\nfunc Fast() bool\n",
	"dep/unsupported/fast_ARCH.s":   "TEXT ·Fast(SB), $0-1\n\tRET\n",
	"dep/unsupported/fast_other.go": "//go:build !ARCH\n\npackage unsupported\n\nfunc Fast() bool { return false }\n",
}

// portableTestModule writes the fixture and answers the options that convert its program.
func portableTestModule(t *testing.T) (Options, string) {
	t.Helper()
	isolateConverterPathGlobals(t)

	root := t.TempDir()

	for name, contents := range portableFixture {
		writeModuleFile(t, filepath.Join(root, filepath.FromSlash(strings.ReplaceAll(name, "ARCH", runtime.GOARCH))), strings.ReplaceAll(contents, "ARCH", runtime.GOARCH))
	}

	options := godebugTestOptions()
	options.goPath = build.Default.GOPATH
	options.go2csPath = filepath.Join(root, "runtime")
	options.recurseOutputRoot = filepath.Join(root, "out")
	options.recurse = true
	options.targetPlatform = runtime.GOOS + "/" + runtime.GOARCH
	options.indentSpaces = 4
	options.preferVarDecl = true

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath
	t.Cleanup(resetPortablePackages)

	return options, filepath.Join(root, "prog")
}

func TestPortableFilesReplaceAssembly(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: converts a module")
	}

	options, moduleDir := portableTestModule(t)

	// An earlier conversion's output of the target's own files goes, and a file written by hand stays.
	stale := filepath.Join(options.recurseOutputRoot, "pkg", "example.test", "dep", "complete", "count_"+runtime.GOARCH+".cs")
	byHand := filepath.Join(options.recurseOutputRoot, "pkg", "example.test", "dep", "fewer", "pid_"+runtime.GOARCH+".cs")
	writeModuleFile(t, stale, "namespace go;\n")
	writeModuleFile(t, byHand, "[module: GoManualConversion]\nnamespace go;\n")

	output := captureStdout(t, func() {
		if err := NewModuleConverter(options).ConvertModule(moduleDir); err != nil {
			t.Fatalf("ConvertModule: %v", err)
		}
	})

	const uses = "its assembly does not convert; go2cs uses the module's portable Go files "
	const keeps = "its assembly does not convert, and the module's portable Go files are not used: "

	want := map[string]string{
		"complete":    uses + "(count_other.go)",
		"fewer":       uses + "(all but pid_" + runtime.GOARCH + ".go)",
		"refused":     uses + "(open_other.go)",
		"unsupported": uses + "(fast_other.go)",
		"partial":     "",
		"lacking":     keeps + "example.test/prog does not type-check with them: undefined: lacking.Extra",
		"numbers":     keeps + "table_mips64le.go is for another processor (mips64le) and declares SYS_OPEN",
		"pagesize":    keeps + "pagesize_mips64le.go is for another processor (mips64le) and declares physPageSize",
		"gotsc":       keeps + "BenchStart only returns a constant there",
		"tsc":         keeps + "Now only returns a constant there",
	}

	for name, sentence := range want {
		path := "example.test/dep/" + name
		line := ""

		for _, printed := range strings.Split(output, "\n") {
			if rest, found := strings.CutPrefix(printed, path+": "); found {
				line += rest
			}
		}

		if line != sentence {
			t.Errorf("%s: the log says %q, want %q", path, line, sentence)
		}

		converted, _ := filepath.Glob(filepath.Join(options.recurseOutputRoot, "pkg", "example.test", "dep", name, "*_other.cs"))

		if name == "fewer" {
			if !fileExists(byHand) {
				t.Errorf("%s is written by hand and was removed", byHand)
			}

			_ = os.Remove(byHand)
		}

		target, _ := filepath.Glob(filepath.Join(options.recurseOutputRoot, "pkg", "example.test", "dep", name, "*_"+runtime.GOARCH+".cs"))

		if portable := strings.HasPrefix(sentence, uses); (len(converted) > 0) != (portable && name != "fewer") || (len(target) > 0) == portable {
			t.Errorf("%s converted from portable files %v and from the target's %v", path, converted, target)
		}
	}

	// The language version is the module's go line, which go/packages does not get from its driver.
	loops := readGenerated(t, filepath.Join(options.recurseOutputRoot, "pkg", "example.test", "dep", "complete", "count.cs"))

	if strings.Contains(loops, "ᴛ1") || !strings.Contains(loops, "for (") {
		t.Errorf("a loop of a go 1.18 module converted with a variable per iteration:\n%s", loops)
	}

	section := portableModuleSection()

	for _, line := range []string{
		"- `example.test/dep/complete`: count_other.go\n",
		"  - the type `Pad` has 32 bytes, not 64\n",
		"  - the constant `Width` is 32, not 64\n",
	} {
		if !strings.Contains(section, line) {
			t.Errorf("MODULE.md's section lacks %q:\n%s", line, section)
		}
	}
}

// A module whose only Go for this processor is assembly gives what `go test` gives, from its portable files, and MODULE.md
// names the package. The assembly here is real, for go test builds it. Opt-in as the other converted runs are.
func TestTestsRecurseRunsPortableFiles(t *testing.T) {
	if os.Getenv(testsE2EEnv) != "1" {
		t.Skipf("opt-in (%s=1): builds and runs the converted tests against the converted standard library", testsE2EEnv)
	}

	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Fatalf("%s=1 needs the .NET SDK on PATH: %v", testsE2EEnv, err)
	}

	root := t.TempDir()

	for name, contents := range map[string]string{
		"dep/go.mod":         "module example.test/dep\n\ngo 1.24\n",
		"dep/mix.go":         "package dep\n\nfunc Sum(xs []uint64) (sum uint64) {\n\tfor _, x := range xs {\n\t\tsum += Mix(x)\n\t}\n\n\treturn sum\n}\n",
		"dep/mix_asm.go":     "//go:build amd64 || arm64\n\npackage dep\n\nfunc Mix(x uint64) uint64\n",
		"dep/mix_amd64.s":    "TEXT ·Mix(SB), 4, $0-16\n\tMOVQ x+0(FP), AX\n\tLEAQ 7(AX)(AX*2), AX\n\tMOVQ AX, ret+8(FP)\n\tRET\n",
		"dep/mix_arm64.s":    "TEXT ·Mix(SB), 4, $0-16\n\tMOVD x+0(FP), R0\n\tADD R0<<1, R0, R0\n\tADD $7, R0, R0\n\tMOVD R0, ret+8(FP)\n\tRET\n",
		"dep/mix_generic.go": "//go:build !amd64 && !arm64\n\npackage dep\n\nfunc Mix(x uint64) uint64 { return 3*x + 7 }\n",
		"prog/go.mod":        "module example.test/prog\n\ngo 1.24\n\nrequire example.test/dep v0.1.0\n\nreplace example.test/dep => ../dep\n",
		"prog/prog.go":       "package prog\n\nimport \"example.test/dep\"\n\nfunc Total() uint64 { return dep.Sum([]uint64{1, 2, 1 << 63}) }\n",
		"prog/prog_test.go":  "package prog\n\nimport \"testing\"\n\nfunc TestTotal(t *testing.T) {\n\tif got := Total(); got != 1<<63+30 {\n\t\tt.Fatal(got)\n\t}\n}\n",
	} {
		writeModuleFile(t, filepath.Join(root, filepath.FromSlash(name)), contents)
	}

	outRoot := filepath.Join(root, "out")
	output, err := runTestsRecurseAction(t, "all", filepath.Join(root, "prog"), outRoot)

	if err != nil || !strings.Contains(output, "Validated 1 tests against go test") {
		t.Errorf("the program's one test was not validated against go test: %v\n%s", err, output)
	}

	if module := readGenerated(t, filepath.Join(outRoot, "validation", "example.test", "prog", thirdPartyModuleSummaryName)); !strings.Contains(module, "- `example.test/dep`: mix_generic.go\r\n") {
		t.Errorf("MODULE.md does not name the package that converted from portable files:\n%s", module)
	}
}

func TestPortableFilesOff(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: loads a module")
	}

	options, moduleDir := portableTestModule(t)
	options.noModulePortable = true

	if _, err := NewModuleConverter(options).loadClosure(moduleDir); err != nil {
		t.Fatal(err)
	}

	if len(portablePackages) != 0 {
		t.Errorf("-module-portable=false still changed %v", portablePackages)
	}
}

// Under -tests a package whose own Go tests convert keeps the files `go test` builds, and one without tests does not.
func TestPortableFilesKeepATestedPackage(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: loads a module")
	}

	options, moduleDir := portableTestModule(t)
	dependencyDir := filepath.Join(filepath.Dir(moduleDir), "dep")
	writeModuleFile(t, filepath.Join(dependencyDir, "complete", "count_test.go"), "package complete\n\nimport \"testing\"\n\nfunc TestCount(t *testing.T) { Count(1) }\n")

	for _, withTests := range []bool{false, true} {
		converter := NewModuleConverter(options)
		converter.includeTestClosure = withTests

		if _, err := converter.loadClosure(dependencyDir); err != nil {
			t.Fatal(err)
		}

		if portablePackages["example.test/dep/refused"] == nil {
			t.Errorf("-tests %v: a package without tests kept its assembly", withTests)
		}

		// The module's own package keeps the exported name its portable files lack; as a dependency it need not.
		if portablePackages["example.test/dep/fewer"] != nil {
			t.Errorf("-tests %v: a package of the module lost its exported Pid", withTests)
		}

		if changed := portablePackages["example.test/dep/complete"] != nil; changed == withTests {
			t.Errorf("-tests %v: a package with tests has portable files %v", withTests, changed)
		}
	}
}

// A load through the driver says of every package what go list says, but for the portable package's files.
func TestPortableDriverAnswersAsGoList(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: loads a module")
	}

	_, moduleDir := portableTestModule(t)
	dependencyDir := filepath.Join(filepath.Dir(moduleDir), "dep")
	writeModuleFile(t, filepath.Join(dependencyDir, "complete", "count_test.go"), "package complete\n\nimport \"testing\"\n\nfunc TestCount(t *testing.T) { Count(1) }\n")
	portableFile := filepath.Join(dependencyDir, "complete", "count_other.go")
	portable := map[string]*portablePackage{"example.test/dep/complete": {Files: []string{filepath.Join(dependencyDir, "complete", "count.go"), portableFile}}}

	cfg := &packages.Config{Mode: packages.LoadAllSyntax | packages.NeedModule | packages.NeedForTest, Dir: dependencyDir, Tests: true, Env: converterLoaderEnv()}
	direct, err := packages.Load(cfg, "./complete", "./refused")

	if err != nil {
		t.Fatal(err)
	}

	driven, err := loadWithPortablePackages(cfg, portable, "./complete", "./refused")

	if err != nil {
		t.Fatal(err)
	}

	byID := map[string]*packages.Package{}
	packages.Visit(driven, nil, func(pkg *packages.Package) { byID[pkg.ID] = pkg })
	changed := 0

	packages.Visit(direct, nil, func(want *packages.Package) {
		got := byID[want.ID]

		if got == nil {
			t.Errorf("the driver lost %s", want.ID)
			return
		}

		if len(got.Errors) > 0 {
			t.Errorf("%s: %v", want.ID, got.Errors)
		}

		if strings.HasSuffix(want.PkgPath, ".test") {
			return // the test main go list writes, which nothing converts
		}

		if got.Dir != want.Dir || got.ForTest != want.ForTest || got.Name != want.Name || (got.Module == nil) != (want.Module == nil) {
			t.Errorf("%s: dir %q, for test %q, name %q, module %v; go list says %q, %q, %q, %v", want.ID,
				got.Dir, got.ForTest, got.Name, got.Module, want.Dir, want.ForTest, want.Name, want.Module)
		}

		if slices.Contains(got.GoFiles, portableFile) {
			changed++
			return
		}

		if !slices.Equal(got.GoFiles, want.GoFiles) || !slices.Equal(got.OtherFiles, want.OtherFiles) {
			t.Errorf("%s: files %v and %v; go list says %v and %v", want.ID, got.GoFiles, got.OtherFiles, want.GoFiles, want.OtherFiles)
		}

		// A module older than Go 1.21 reads as 1.21, the oldest version go/types takes from a file. What the converter
		// asks is whether a loop has one variable or one per iteration (loopVarVersion.go).
		perLoop := func(fileVersion string) bool { return version.Compare(fileVersion, "go1.22") < 0 }

		for i, file := range want.Syntax {
			if was, is := want.TypesInfo.FileVersions[file], got.TypesInfo.FileVersions[got.Syntax[i]]; perLoop(was) != perLoop(is) {
				t.Errorf("%s: %s is read as %s; go list's load reads it as %s", want.ID, want.GoFiles[i], is, was)
			}
		}
	})

	// The package itself, and its variant with the test files.
	if changed != 2 {
		t.Errorf("%d packages have the portable files, want 2", changed)
	}
}

// captureStdout runs action and answers what it printed.
func captureStdout(t *testing.T, action func()) string {
	t.Helper()

	reader, writer, err := os.Pipe()

	if err != nil {
		t.Fatal(err)
	}

	printed := make(chan string)

	go func() {
		contents, _ := io.ReadAll(reader)
		printed <- string(contents)
	}()

	saved := os.Stdout
	os.Stdout = writer

	defer func() { os.Stdout = saved }()

	func() {
		defer writer.Close()
		action()
	}()

	return <-printed
}
