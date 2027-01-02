// portableFiles_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/build"
	"go/version"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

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

// Loops keeps one variable for the whole loop: the module's go line is older than 1.22.
func Loops() (all []func() int) {
	for i := 0; i < 3; i++ {
		all = append(all, func() int { return i })
	}

	return all
}
`,
	"dep/complete/count_ARCH.go":  "package complete\n\nfunc Count(x uint64) int\n",
	"dep/complete/count_ARCH.s":   "TEXT ·Count(SB), $0-16\n\tRET\n",
	"dep/complete/count_other.go": "//go:build !ARCH\n\npackage complete\n\nimport \"go/version\"\n\nfunc Count(x uint64) int {\n\tif version.IsValid(\"go1\") {\n\t\tx++\n\t}\n\n\treturn int(x)\n}\n",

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

// listPortable puts packages of a fixture's module on go2cs's list for one test, as if they had run beside Go.
func listPortable(t *testing.T, module string, packages ...string) {
	t.Helper()

	previous := portableModules
	portableModules = maps.Clone(previous)
	portableModules[module] = portableListed{versions: []string{""}, packages: packages} // a module in a directory has no version
	t.Cleanup(func() { portableModules = previous })
}

// TestPortableDifference is rule 4, one package per case: the target's own file, the portable one, and the file of both.
// The first cases are forms that printed another number than Go with exit code 0.
func TestPortableDifference(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: loads a module")
	}

	const loop = "func sum(b []byte) (s uint64) { for _, x := range b { s += uint64(x) }; return s }\n"
	const sum = "func sum(b []byte) uint64\n"
	const user = "func Sum(b []byte) uint64 { return sum(b) }\n"

	for _, test := range []struct{ name, common, target, portable, want string }{
		{"exported constant", user, "const BlockSize = 64\n" + sum, "const BlockSize = 16\n" + loop, "BlockSize is 16 there and 64 here"},
		{"exported string", user, "const Impl = \"asm\"\n" + sum, "const Impl = \"generic\"\n" + loop, `Impl is "generic" there and "asm" here`},
		{"exported alias", user, "type Word = uint64\n" + sum, "type Word = uint32\n" + loop, "the type Word is another there"},
		{"exported type", user, "type Hash struct{ h [5]uint64 }\n" + sum, "type Hash struct{ h [5]uint32 }\n" + loop, "the type Hash is another there"},
		{"exported bool", user, "const Fast = true\n" + sum, "const Fast = false\n" + loop, "the constant Fast is false there and true here"},
		{"constant read by a common file", user + "func Chunks(n int) int { return n / chunk }\n", "const chunk = 4096\n" + sum, "const chunk = 256\n" + loop, "chunk is 256 there and 4096 here"},
		{"constant behind a common array", user + "type Block [size]byte\n", "const size = 64\n" + sum, "const size = 16\n" + loop, "the type Block is another there"},
		{"constant of the replaced files alone", user, "const lanes = 8\nvar _ = lanes\n" + sum, "const lanes = 1\nvar _ = lanes\n" + loop, ""},
		{"zero two calls deep", "func Ticks() uint64 { return read() }\nfunc read() uint64 { return ticks() }\n", "func ticks() uint64\n", "func ticks() uint64 { return 0 }\n", "ticks only returns 0 there"},
		{"zero through a call", "func Ticks() uint64 { return ticks() }\n", "func ticks() uint64\n", "func ticks() uint64 { return none() }\nfunc none() uint64 { return 0 }\n", "ticks only returns 0 there"},
		{"zero in an exported variable", "var Freq = freq()\n", "func freq() int64\n", "func freq() int64 { return 0 }\n", "freq only returns 0 there"},
		{"zero as a named constant", "func Both() int { return Level() }\n", "func Level() int\n", "const none = 0\n\nfunc Level() int { return none }\n", "Level only returns 0 there"},
		{"zero for the processor's name", "import \"runtime\"\n\nfunc Sum(b []byte) uint64 { if runtime.GOARCH == \"PROCESSOR\" { return fast(b) }; return slow(b) }\n" + strings.ReplaceAll(loop, "sum(", "slow("),
			"func fast(b []byte) uint64\n", "func fast(b []byte) uint64 { return 0 }\n", "fast only returns 0 there"},
		{"an empty body", "func Fill(b []byte) { fill(b) }\n", "func fill(b []byte)\n", "func fill(b []byte) {}\n", "fill only returns nothing there"},
		{"a composite of zeros", "func Mul(a [2]uint64) [2]uint64 { return mul(a) }\n", "func mul(a [2]uint64) [2]uint64\n", "func mul(a [2]uint64) [2]uint64 { return [2]uint64{} }\n", "mul only returns [2]uint64{} there"},
		{"an exported number nothing computes", user + "var Freq uint64\n", "func init() { Freq = ask() }\nfunc ask() uint64\n" + sum, loop, "Freq is always its zero value there"},
		{"false", "func Fast() bool { return fast() }\n", "func fast() bool\n", "func fast() bool { return false }\n", ""},
		{"an unused stub", "func Sum(b []byte) uint64 { if useAsm { return fast(b) }; return slow(b) }\n" + strings.ReplaceAll(loop, "sum(", "slow("),
			"var useAsm = detect()\nfunc detect() bool\nfunc fast(b []byte) uint64\n", "const useAsm = false\nfunc fast(b []byte) uint64 { return 0 }\n", ""},
		{"a stub after a return", "var useAsm = false\n\nfunc Sum(b []byte) uint64 { if !useAsm { return slow(b) }; return fast(b) }\n" + strings.ReplaceAll(loop, "sum(", "slow("),
			"func init() { useAsm = detect() }\nfunc detect() bool\nfunc fast(b []byte) uint64\n", "func fast(b []byte) uint64 { return 0 }\n", ""},
		{"an answer the target gives too", "func Runs(b []byte) (int, int) { return runs(b) }\n", "var fast = detect()\nfunc detect() bool\nfunc runsAsm(b []byte) int\nfunc runs(b []byte) (int, int) { if fast { return runsAsm(b), len(b) }; return 0, 1 }\n",
			"func runs(b []byte) (int, int) { return 0, 1 }\n", ""},
		{"another algorithm in 32-bit words", user, sum, "func sum(b []byte) uint64 { var s uint32; for _, x := range b { s += uint32(x) }; return uint64(s) }\n", ""},
		{"the width of its words", user + "func Bits() int { return bits() }\n", sum + "func bits() int\n", loop + "func bits() int { return 32 }\n", "bits only returns 32 there"},
		{"a variable for a function", "func Sum(b []byte) uint64 { return sum(b) }\n", "var sum func(b []byte) uint64 = sumAsm\nfunc sumAsm(b []byte) uint64\n", strings.ReplaceAll(loop, "range b", "range b[:]"), ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			isolateConverterPathGlobals(t)

			root := t.TempDir()
			write := func(name string, contents string) {
				writeModuleFile(t, filepath.Join(root, strings.ReplaceAll(name, "PROCESSOR", runtime.GOARCH)), strings.ReplaceAll(contents, "PROCESSOR", runtime.GOARCH))
			}

			write("go.mod", "module example.test/one\n\ngo 1.24\n")
			write("one.go", "package one\n\n"+test.common)
			write("one_PROCESSOR.go", "package one\n\n"+test.target)
			write("one_PROCESSOR.s", "")
			write("one_other.go", "//go:build !PROCESSOR\n\npackage one\n\n"+test.portable)

			listPortable(t, "example.test/one", "")

			options := godebugTestOptions()
			options.recurse = true
			options.targetPlatform = runtime.GOOS + "/" + runtime.GOARCH
			t.Cleanup(resetPortablePackages)
			converter := NewModuleConverter(options)

			if _, err := converter.loadClosure(root); err != nil {
				t.Fatal(err)
			}

			var got string

			for _, refusal := range converter.portableRefusals {
				got += refusal.reason
			}

			if got != test.want || (portablePackages["example.test/one"] == nil) != (test.want != "") {
				t.Errorf("got %q, want %q; portable %v", got, test.want, portablePackages)
			}
		})
	}
}

// The program of P3's reading of rule 4: every line it prints is a constant, a size or a loop length, and one processor's
// file is chosen by its name. Each package keeps the target's files, and the log names the first constant that differs.
func TestPortableFilesKeepTheTargetsNumbers(t *testing.T) {
	const common = "package g\n\nfunc Sum(b []byte) uint64 { return sum(b) }\nfunc Pad(n int) int { return (n + BlockSize - 1) / BlockSize * BlockSize }\nfunc Chunks(n int) int { return (n + chunk - 1) / chunk }\n"
	const probe = "func probe() uint64 { return uint64(len(Arch)) }\n"

	listPortable(t, "example.com/app", "g", "h")

	out, stdout, _ := convertModuleFiles(t, map[string]string{
		"app/go.mod": "module example.com/app\n\ngo 1.24\n",
		"app/main.go": "package main\n\nimport (\n\t\"fmt\"\n\t\"runtime\"\n\t\"unsafe\"\n\n\t\"example.com/app/g\"\n\t\"example.com/app/h\"\n)\n\n" +
			"func main() {\n\tfmt.Println(g.BlockSize, g.Impl, unsafe.Sizeof(g.Word(0)), g.Pad(100), g.Chunks(10000), h.Arch, h.CacheLineSize, runtime.GOARCH)\n}\n",
		"app/g/g.go":          common,
		"app/g/g_amd64.go":    "package g\n\nconst BlockSize = 64\nconst Impl = \"asm\"\n\ntype Word = uint64\n\nconst chunk = 4096\n\nfunc sum(b []byte) uint64\n",
		"app/g/g_amd64.s":     "",
		"app/g/g_other.go":    "//go:build !amd64\n\npackage g\n\nconst BlockSize = 16\nconst Impl = \"generic\"\n\ntype Word = uint32\n\nconst chunk = 256\n\nfunc sum(b []byte) (s uint64) {\n\tfor _, x := range b {\n\t\ts += uint64(x)\n\t}\n\n\treturn s\n}\n",
		"app/h/h.go":          "package h\n\nfunc Probe() uint64 { return probe() + uint64(CacheLineSize) }\n",
		"app/h/h_amd64.go":    "package h\n\nconst Arch = \"amd64\"\nconst CacheLineSize = 64\n\nfunc probe() uint64\n",
		"app/h/h_amd64.s":     "",
		"app/h/h_mips64le.go": "package h\n\nconst Arch = \"mips64le\"\nconst CacheLineSize = 32\n\n" + probe,
		"app/h/h_other.go":    "//go:build !amd64 && !mips64le\n\npackage h\n\nconst Arch = \"other\"\nconst CacheLineSize = 64\n\n" + probe,
	})

	for name, reason := range map[string]string{"g": "BlockSize is 16 there and 64 here", "h": `Arch is "mips64le" there and "amd64" here`} {
		if line := "example.com/app/" + name + ": its assembly does not convert, and the module's portable Go files are not used: " + reason; !strings.Contains(stdout, line) {
			t.Errorf("the log must say %q:\n%s", line, stdout)
		}

		folder := filepath.Join(out, "src", "example.com", "app", name)

		if !fileExists(filepath.Join(folder, name+"_amd64.cs")) || fileExists(filepath.Join(folder, name+"_other.cs")) {
			t.Errorf("%s must convert from the target's files", name)
		}
	}
}

// unlisted are packages whose portable files give other numbers than their assembly in forms the rules do not see: P3's
// reading of the seat before the list (PF03 and PF04 of 2026-12-28). A program that only reads one of them would print
// another number with exit code 0, where the assembly stub stops and names itself.
var unlisted = map[string]string{
	"app/go.mod": "module example.com/app\n\ngo 1.24\n",
	"app/main.go": "package main\n\nimport (\n\t\"example.com/app/argument\"\n\t\"example.com/app/invalid\"\n\t\"example.com/app/lines\"\n\t\"example.com/app/stored\"\n\t\"example.com/app/switched\"\n)\n\n" +
		"func main() {\n\tprintln(stored.Pad(100), stored.Sum(nil), invalid.Valid(nil), lines.Sum(nil), argument.Update(1, nil), switched.Sum(nil))\n}\n",

	// The width is a constant in one choice and a variable that init stores in the other.
	"app/stored/stored.go":       "package stored\n\nfunc Sum(b []byte) uint64 { return sum(b) }\nfunc Pad(n int) int { return (n + width - 1) / width * width }\n",
	"app/stored/stored_amd64.go": "package stored\n\nconst width = 64\n\nfunc sum(b []byte) uint64\n",
	"app/stored/stored_amd64.s":  "",
	"app/stored/stored_other.go": "//go:build !amd64\n\npackage stored\n\nvar width int\n\nfunc init() { width = 16 }\n\nfunc sum(b []byte) (s uint64) {\n\tfor _, x := range b {\n\t\ts += uint64(x)\n\t}\n\n\treturn s\n}\n",

	// `false` is this function's answer, not a word for "not supported".
	"app/invalid/invalid.go":       "package invalid\n\nimport \"runtime\"\n\nfunc Valid(b []byte) bool { return runtime.GOARCH != \"amd64\" || validAsm(b) }\n",
	"app/invalid/invalid_amd64.go": "package invalid\n\nfunc validAsm(b []byte) bool\n",
	"app/invalid/invalid_amd64.s":  "",
	"app/invalid/invalid_other.go": "//go:build !amd64\n\npackage invalid\n\nfunc validAsm(b []byte) bool { return false }\n",

	// A stub of two lines, and one that hands its argument back.
	"app/lines/lines.go":             "package lines\n\nimport \"runtime\"\n\nfunc Sum(b []byte) uint64 {\n\tif runtime.GOARCH == \"amd64\" {\n\t\treturn sumAsm(b)\n\t}\n\n\treturn uint64(len(b))\n}\n",
	"app/lines/lines_amd64.go":       "package lines\n\nfunc sumAsm(b []byte) uint64\n",
	"app/lines/lines_amd64.s":        "",
	"app/lines/lines_other.go":       "//go:build !amd64\n\npackage lines\n\nfunc sumAsm(b []byte) uint64 {\n\tvar s uint64\n\treturn s\n}\n",
	"app/argument/argument.go":       "package argument\n\nimport \"runtime\"\n\nfunc Update(crc uint32, p []byte) uint32 {\n\tif runtime.GOARCH == \"amd64\" {\n\t\treturn updateAsm(crc, p)\n\t}\n\n\treturn crc + uint32(len(p))\n}\n",
	"app/argument/argument_amd64.go": "package argument\n\nfunc updateAsm(crc uint32, p []byte) uint32\n",
	"app/argument/argument_amd64.s":  "",
	"app/argument/argument_other.go": "//go:build !amd64\n\npackage argument\n\nfunc updateAsm(crc uint32, p []byte) uint32 { return crc }\n",

	// A switch that another package sets.
	"app/switched/switched.go":       "package switched\n\nfunc Sum(b []byte) uint64 {\n\tif UseAsm {\n\t\treturn sumFast(b)\n\t}\n\n\treturn uint64(len(b))\n}\n",
	"app/switched/switched_amd64.go": "package switched\n\nvar UseAsm = true\n\nfunc sumFast(b []byte) uint64\n",
	"app/switched/switched_amd64.s":  "",
	"app/switched/switched_other.go": "//go:build !amd64\n\npackage switched\n\nvar UseAsm = false\n\nfunc sumFast(b []byte) uint64 { return 0 }\n",
}

// A package that nobody chose keeps the target's files and its stubs, and the end of the run names the option for it.
func TestPortableFilesOnlyWhereChosen(t *testing.T) {
	names := []string{"argument", "invalid", "lines", "stored", "switched"}

	out, stdout, stderr := convertModuleFiles(t, unlisted)
	want := "\nPackages above whose module also has Go files for such functions, meant for processors it has no assembly for:\n"

	for _, name := range names {
		want += "  example.com/app/" + name + ": " + name + "_other.go\n"
		folder := filepath.Join(out, "src", "example.com", "app", name)

		if !fileExists(filepath.Join(folder, name+"_amd64.cs")) || fileExists(filepath.Join(folder, name+"_other.cs")) {
			t.Errorf("%s must convert from the target's files", name)
		}
	}

	want += "go2cs has not compared them with the assembly. To convert from them: -module-portable=example.com/app\n"

	if !strings.Contains(stdout, want) || strings.Contains(stdout, "go2cs uses the module's portable Go files") {
		t.Errorf("the run must end with %q:\n%s", want, stdout)
	}

	if stubs := strings.Count(stderr, diagnosticAsmStubUnforwarded); stubs != len(names) {
		t.Errorf("%d warnings of a function without a body, want %d:\n%s", stubs, len(names), stderr)
	}
}

// -module-portable takes a module's packages, one package or every one, and the rules that would refuse one warn.
func TestPortableFilesByName(t *testing.T) {
	const stored = "example.com/app/stored: its assembly does not convert; go2cs uses the module's portable Go files (stored_other.go)"
	const numbers = "example.com/app/numbers: a program can tell its portable Go files from its assembly: "

	files := maps.Clone(unlisted)
	files["app/main.go"] = strings.ReplaceAll(files["app/main.go"], "import (\n", "import (\n\t_ \"example.com/app/numbers\"\n")
	files["app/numbers/numbers_amd64.go"] = "package numbers\n\nconst BlockSize = 64\nconst Lanes = 8\n\nfunc Ticks() uint64\n"
	files["app/numbers/numbers_amd64.s"] = ""
	files["app/numbers/numbers_other.go"] = "//go:build !amd64\n\npackage numbers\n\nconst BlockSize = 16\nconst Lanes = 1\n\nfunc Ticks() uint64 { return 0 }\n"

	for _, test := range []struct {
		value    string
		packages int
	}{{"all", 6}, {"example.com/app", 6}, {"example.com/app/stored", 1}, {"example.com/app/stored,example.com/app/numbers", 2}, {"example.com/ap", 0}, {"none", 0}} {
		t.Run(test.value, func(t *testing.T) {
			_, stdout, stderr := convertModuleFiles(t, files, func(options *Options) {
				names, err := parseModulePortable(test.value)

				if err != nil {
					t.Fatal(err)
				}

				options.modulePortable = names
			})

			if unknown := "\n-module-portable=example.com/ap: no module or package of this conversion has that name.\n"; strings.Contains(stdout, unknown) != (test.value == "example.com/ap") || strings.Count(stdout, "has that name") > 1 {
				t.Errorf("a name that is no package, and only such a name, must be told:\n%s", stdout)
			}

			if len(portablePackages) != test.packages || strings.Contains(stdout, stored) != (test.packages > 0) {
				t.Errorf("%d packages converted from portable files, want %d:\n%s", len(portablePackages), test.packages, stdout)
			}

			for _, warning := range []string{"BlockSize is 16 there and 64 here", "Lanes is 1 there and 8 here", "Ticks only returns 0 there"} {
				if strings.Contains(stderr, numbers+warning) != (test.packages > 1) {
					t.Errorf("the warning %q must stand exactly where the option names numbers:\n%s", warning, stderr)
				}
			}
		})
	}

	for _, value := range []string{"true", "false", "all,example.com/app", "none,all", "-recurse"} {
		if _, err := parseModulePortable(value); err == nil {
			t.Errorf("-module-portable=%s must be refused", value)
		}
	}
}

// An output root is converted into again with another choice: the C# of the files that this one leaves out goes, in both
// directions, and what is written by hand stays. A listed package that an option turned off is not called uncompared, and
// the log names the version that was compared when the module is at another.
func TestPortableFilesInOneRootTwice(t *testing.T) {
	listPortable(t, "example.com/app", "stored")
	portableModules["example.com/app"] = portableListed{versions: []string{"v1.2.3"}, packages: []string{"stored"}}

	shared := t.TempDir()
	folder := filepath.Join(shared, "src", "example.com", "app", "stored")
	byHand := filepath.Join(folder, "stored_arm.cs")
	writeModuleFile(t, byHand, "[module: GoManualConversion]\nnamespace go;\n")

	files := maps.Clone(unlisted)
	files["app/stored/stored_arm.go"] = "package stored\n\nconst unused = 1\n"

	for run, portable := range []bool{true, false, true} {
		_, stdout, _ := convertModuleFiles(t, files, func(options *Options) {
			options.go2csPath = shared

			if !portable {
				options.modulePortable = []string{portableNone}
			}
		})

		if fileExists(filepath.Join(folder, "stored_amd64.cs")) == portable || fileExists(filepath.Join(folder, "stored_other.cs")) != portable || !fileExists(byHand) {
			t.Errorf("run %d: the folder holds the files of another choice, or lost the one written by hand", run+1)
		}

		if want := "(stored_other.go); they were compared with Go at v1.2.3, not at this version\n"; strings.Contains(stdout, want) != portable {
			t.Errorf("run %d: %q must stand exactly where the list chose the files:\n%s", run+1, want, stdout)
		}

		if want := "These are on go2cs's list of packages compared with Go, which this run's options turned off. To convert from them: -module-portable=example.com/app\n"; strings.Contains(stdout, want) == portable {
			t.Errorf("run %d: %q must stand exactly where an option turned the list off:\n%s", run+1, want, stdout)
		}
	}
}

// TestPortableListIsDocumented compares go2cs's list with the page's table, which says what ran beside Go.
func TestPortableListIsDocumented(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("..", "..", "docs", "ConvertingAModule.md"))

	if err != nil {
		t.Fatal(err)
	}

	var rows []string

	for line := range strings.Lines(string(page)) {
		if strings.HasPrefix(line, "| `") {
			rows = append(rows, strings.TrimRight(line, "\r\n"))
		}
	}

	var want []string

	for _, module := range slices.Sorted(maps.Keys(portableModules)) {
		listed := portableModules[module]

		if len(listed.versions) == 0 || len(listed.packages) == 0 {
			t.Errorf("%s names no version or no package", module)
		}

		packages := make([]string, 0, len(listed.packages))

		for _, name := range listed.packages {
			if name == "" {
				packages = append(packages, "its first")
			} else {
				packages = append(packages, "`"+name+"`")
			}
		}

		want = append(want, fmt.Sprintf("| `%s` | %s | %s |", module, strings.Join(packages, ", "), strings.Join(listed.versions, ", ")))
	}

	if !slices.Equal(rows, want) {
		t.Errorf("docs/ConvertingAModule.md's table must be:\n%s\nit is:\n%s", strings.Join(want, "\n"), strings.Join(rows, "\n"))
	}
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
	listPortable(t, "example.test/dep", "complete", "fewer", "partial", "lacking", "numbers", "pagesize", "gotsc", "tsc", "refused", "unsupported")

	// An earlier conversion's output of the target's own files is set aside (staleOutputs.go), and a file written by hand stays.
	stale := filepath.Join(options.recurseOutputRoot, "pkg", "example.test", "dep", "complete", "count_"+runtime.GOARCH+".cs")
	byHand := filepath.Join(options.recurseOutputRoot, "pkg", "example.test", "dep", "fewer", "pid_"+runtime.GOARCH+".cs")
	writeModuleFile(t, stale, "namespace go.example.test.dep;\n\npartial class complete_package {\n} // end complete_package\n")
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
		"gotsc":       keeps + "BenchStart only returns 0 there",
		"tsc":         keeps + "rdtsc only returns 0 there",
	}

	if !fileExists(stale+".old") || !strings.Contains(output, "gives way to the module's portable Go files") {
		t.Errorf("%s is not set aside and said:\n%s", stale, output)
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
		"- `example.test/dep/fewer`: all but pid_" + runtime.GOARCH + ".go\n  - `Pid` is not declared\n",
	} {
		if !strings.Contains(section, line) {
			t.Errorf("MODULE.md's section lacks %q:\n%s", line, section)
		}
	}
}

// The C# of a test file that this choice leaves out is set aside and said, for the test project compiles every _test.cs in its folder.
// One written by hand stays, and a run without tests leaves both alone.
func TestReplacedTestFilesAreSetAside(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	pkg := &packages.Package{PkgPath: "example.test/sum", Dir: dir, IgnoredFiles: []string{filepath.Join(dir, "sum_arm64_test.go"), filepath.Join(dir, "sum_s390x_test.go")}}

	portablePackages = map[string]*portablePackage{pkg.PkgPath: {dir: dir, removedTests: []string{"sum_amd64_test.go"}, addedTests: []string{"sum_arm64_test.go"}}}
	t.Cleanup(resetPortablePackages)

	for _, name := range []string{"sum_amd64_test.cs", "sum_arm64_test.cs", "sum_test.cs"} {
		writeModuleFile(t, filepath.Join(out, name), "namespace go;\n")
	}

	writeModuleFile(t, filepath.Join(out, "sum_s390x_test.cs"), "[module: GoManualConversion]\nnamespace go;\n")
	takeStaleOutputSummary()

	names := func() (found []string) {
		entries, err := os.ReadDir(out)

		if err != nil {
			t.Fatal(err)
		}

		for _, entry := range entries {
			found = append(found, entry.Name())
		}

		return found
	}

	before := names()

	if err := setAsideReplacedTests(pkg, out, Options{recurse: true}); err != nil || !slices.Equal(names(), before) {
		t.Errorf("a run without tests touched %v (%v)", names(), err)
	}

	if err := setAsideReplacedTests(pkg, out, Options{recurse: true, convertTests: true}); err != nil {
		t.Fatal(err)
	}

	if want := []string{"sum_amd64_test.cs.old", "sum_arm64_test.cs", "sum_s390x_test.cs", "sum_test.cs"}; !slices.Equal(names(), want) {
		t.Errorf("the folder holds %v, want %v", names(), want)
	}

	if want := "sum_amd64_test.cs.old (sum_amd64_test.go gives way to the module's portable Go files)"; !strings.Contains(takeStaleOutputSummary(), want) {
		t.Errorf("the end of the run does not say %q", want)
	}
}

// A module whose only Go for this processor is assembly gives what `go test` gives, from its portable files, and MODULE.md
// names the package. The program's own package runs its portable files on both sides, with their tests. The assembly here is real, for go test builds it. Opt-in as the other converted runs are.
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
		"prog/half_asm.go":   "//go:build amd64 || arm64\n\npackage prog\n\nfunc half(x uint64) uint64\n",
		"prog/half_amd64.s":  "TEXT ·half(SB), 4, $0-16\n\tMOVQ x+0(FP), AX\n\tSHRQ $1, AX\n\tMOVQ AX, ret+8(FP)\n\tRET\n",
		"prog/half_arm64.s":  "TEXT ·half(SB), 4, $0-16\n\tMOVD x+0(FP), R0\n\tLSR $1, R0, R0\n\tMOVD R0, ret+8(FP)\n\tRET\n",
		"prog/half_go.go":    "//go:build !amd64 && !arm64\n\npackage prog\n\nfunc half(x uint64) uint64 { return x / 2 }\n",
		"prog/asm_test.go":   "//go:build amd64 || arm64\n\npackage prog\n\nimport \"testing\"\n\nfunc TestAssembly(t *testing.T) {}\n",
		"prog/half_test.go":  "//go:build !amd64 && !arm64\n\npackage prog\n\nimport \"testing\"\n\nfunc TestHalf(t *testing.T) {\n\tif half(84) != 42 {\n\t\tt.Fatal(half(84))\n\t}\n}\n",
		"prog/prog_test.go":  "package prog\n\nimport \"testing\"\n\nfunc TestTotal(t *testing.T) {\n\tif got := Total(); got != 1<<63+30 {\n\t\tt.Fatal(got)\n\t}\n}\n",
	} {
		writeModuleFile(t, filepath.Join(root, filepath.FromSlash(name)), contents)
	}

	outRoot := filepath.Join(root, "out")
	output, err := runTestsRecurseAction(t, "all", filepath.Join(root, "prog"), outRoot, "-module-portable=all")

	if err != nil || !strings.Contains(output, "Validated 2 tests against go test") {
		t.Errorf("the program's two tests were not validated against go test: %v\n%s", err, output)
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
	listPortable(t, "example.test/dep", "complete", "fewer")
	options.modulePortable = []string{portableNone}

	if _, err := NewModuleConverter(options).loadClosure(moduleDir); err != nil {
		t.Fatal(err)
	}

	if len(portablePackages) != 0 {
		t.Errorf("-module-portable=none still changed %v", portablePackages)
	}
}

// Under -tests a package whose own Go tests convert takes portable files too, unless its tests need the assembly's own.
func TestPortableFilesOfATestedPackage(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: loads a module")
	}

	options, moduleDir := portableTestModule(t)
	listPortable(t, "example.test/dep", "complete", "fewer", "refused", "unsupported")
	dependencyDir := filepath.Join(filepath.Dir(moduleDir), "dep")
	writeModuleFile(t, filepath.Join(dependencyDir, "complete", "count_test.go"), "package complete\n\nimport \"testing\"\n\nfunc TestCount(t *testing.T) { Count(1) }\n")
	writeModuleFile(t, filepath.Join(dependencyDir, "refused", "open_"+runtime.GOARCH+".go"), "package refused\n\nconst direct = 1\n\nfunc Open() error\n")
	writeModuleFile(t, filepath.Join(dependencyDir, "refused", "open_test.go"), "package refused\n\nimport \"testing\"\n\nfunc TestOpen(t *testing.T) { _ = direct }\n")

	for _, withTests := range []bool{false, true} {
		converter := NewModuleConverter(options)
		converter.includeTestClosure = withTests

		if _, err := converter.loadClosure(dependencyDir); err != nil {
			t.Fatal(err)
		}

		if portablePackages["example.test/dep/unsupported"] == nil || portablePackages["example.test/dep/complete"] == nil {
			t.Errorf("-tests %v: a package kept its assembly", withTests)
		}

		// The module's own package keeps the exported name its portable files lack; as a dependency it need not.
		if portablePackages["example.test/dep/fewer"] != nil {
			t.Errorf("-tests %v: a package of the module lost its exported Pid", withTests)
		}

		if changed := portablePackages["example.test/dep/refused"] != nil; changed == withTests {
			t.Errorf("-tests %v: a package whose test names what only the target's file has converts from portable files: %v", withTests, changed)
		}
	}
}

// followFixture is a program and a module whose bits package counts in assembly for amd64 and in Go, through a package
// the amd64 file never imports, for every other processor. The module's first package picks its engine by processor and
// holds no assembly itself.
func followFixture() map[string]string {
	return map[string]string{
		"app/go.mod":  "module example.com/app\n\ngo 1.23\n\nrequire example.com/asmlib v0.0.0\n\nreplace example.com/asmlib => ../asmlib\n",
		"app/main.go": "package main\n\nimport (\n\t\"example.com/asmlib\"\n\t\"example.com/asmlib/stat\"\n)\n\nfunc main() { println(asmlib.Engine(1), asmlib.Count(7), stat.Inode()) }\n",

		"asmlib/go.mod":           "module example.com/asmlib\n\ngo 1.23\n",
		"asmlib/lib.go":           "package asmlib\n\nimport \"example.com/asmlib/internal/bits\"\n\nfunc Count(x uint64) int { return bits.Count([]uint64{x}) }\n",
		"asmlib/engine_amd64.go":  "package asmlib\n\nfunc Engine(x uint64) string {\n\tif x > 0 {\n\t\treturn \"machine code\"\n\t}\n\n\treturn \"\"\n}\n",
		"asmlib/engine_others.go": "//go:build !amd64\n\npackage asmlib\n\nfunc Engine(x uint64) string {\n\tif x > 0 {\n\t\treturn \"interpreter\"\n\t}\n\n\treturn \"\"\n}\n",

		// This package reaches no assembly: another processor's file would answer less than Go does here.
		"asmlib/stat/stat_amd64.go":  "package stat\n\nfunc Inode() uint64 { return 2 }\n",
		"asmlib/stat/stat_others.go": "//go:build !amd64\n\npackage stat\n\nfunc Inode() uint64 { return 0 }\n",

		"asmlib/internal/bits/bits.go":         "package bits\n\n// Count counts.\nfunc Count(words []uint64) (n int) { return count(words) }\n",
		"asmlib/internal/bits/count_amd64.go":  "package bits\n\nimport \"example.com/asmlib/internal/cpu\"\n\nvar fast = cpu.Fast\n\nfunc count(words []uint64) (n int)\n",
		"asmlib/internal/bits/count_amd64.s":   "TEXT ·count(SB), 4, $0-32\n\tMOVQ words_base+0(FP), AX\n\tMOVQ (AX), AX\n\tPOPCNTQ AX, AX\n\tMOVQ AX, n+24(FP)\n\tRET\n",
		"asmlib/internal/bits/count_others.go": "//go:build !amd64\n\npackage bits\n\nimport \"example.com/asmlib/internal/slow\"\n\nfunc count(words []uint64) (n int) { return slow.One(words[0]) }\n",
		"asmlib/internal/cpu/cpu.go":           "package cpu\n\nvar Fast = detect()\n\nfunc detect() bool { return true }\n",
		"asmlib/internal/slow/slow.go":         "package slow\n\nimport \"math/bits\"\n\nvar ones = bits.OnesCount64\n\nfunc init() { ones(1) }\n\nfunc One(x uint64) int { return ones(x) }\n",
	}
}

// convertModuleFiles converts app/ of the files for linux/amd64 and answers the output root, what the run printed and
// what it warned.
func convertModuleFiles(t *testing.T, files map[string]string, change ...func(*Options)) (out string, stdout string, stderr string) {
	t.Helper()
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: converts a module")
	}

	root := t.TempDir()

	for name, content := range files {
		writeModuleFile(t, filepath.Join(root, filepath.FromSlash(name)), content)
	}

	options := godebugTestOptions()
	options.goPath = build.Default.GOPATH
	options.go2csPath = filepath.Join(root, "out")
	options.recurse = true
	options.targetPlatform = "linux/amd64"
	options.indentSpaces = 4
	options.preferVarDecl = true
	options.useChannelOperators = true

	for _, apply := range change {
		apply(&options)
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath
	t.Cleanup(resetPortablePackages)

	var err error

	stdout = captureStdout(t, func() {
		stderr = captureStderr(t, func() { err = NewModuleConverter(options).ConvertModule(filepath.Join(root, "app")) })
	})

	if err != nil {
		t.Fatalf("ConvertModule: %v\n%s", err, stderr)
	}

	return options.go2csPath, stdout, stderr
}

// A package that holds no assembly and picks by processor what reaches some takes the module's portable file too.
func TestPortableFilesFollowAssembly(t *testing.T) {
	const line = "example.com/asmlib: it picks by processor what reaches assembly"

	for _, test := range []struct {
		name, others string // engine_others.go after its package clause
		follows      bool
		says         string
	}{
		{"complete", "func Engine(x uint64) string {\n\tif x > 0 {\n\t\treturn \"interpreter\"\n\t}\n\n\treturn \"\"\n}\n", true, line + "; go2cs uses the module's portable Go files (engine_others.go)"},
		{"another constant", "const Width = 1\n\nfunc Engine(x uint64) string {\n\tif x > 0 {\n\t\treturn \"interpreter\"\n\t}\n\n\treturn \"\"\n}\n", false,
			line + ", and the module's portable Go files are not used: `Width` is declared, which the target's files do not have"},
		{"a panic alone", "func Engine(x uint64) string { panic(\"no engine\") }\n", false, line + ", and the module's portable Go files are not used: Engine only panics there"},
	} {
		t.Run(test.name, func(t *testing.T) {
			listPortable(t, "example.com/asmlib", "", "stat", "internal/bits")
			files := followFixture()
			files["asmlib/engine_others.go"] = "//go:build !amd64\n\npackage asmlib\n\n" + test.others
			out, stdout, stderr := convertModuleFiles(t, files)

			converted := func(path string) bool {
				return fileExists(filepath.Join(out, "pkg", "example.com", "asmlib", filepath.FromSlash(path)))
			}

			if converted("engine_others.cs") != test.follows || converted("engine_amd64.cs") == test.follows || !strings.Contains(stdout, test.says) {
				t.Errorf("the log must say %q:\n%s", test.says, stdout)
			}

			if !converted("internal/bits/count_others.cs") || converted("internal/bits/count_amd64.cs") || strings.Contains(stderr, diagnosticAsmStubUnforwarded) {
				t.Errorf("bits must convert from count_others.go alone:\n%s", stderr)
			}

			if !converted("stat/stat_amd64.cs") || converted("stat/stat_others.cs") {
				t.Error("a package that reaches no assembly must keep the target's file")
			}

			// Only the portable file imports slow, and only the target's imports cpu.
			start := readGenerated(t, filepath.Join(out, "src", "example.com", "app", "package_init.cs"))

			if !converted("internal/slow/slow.cs") || converted("internal/cpu/cpu.cs") || !strings.Contains(start, "slow_package") || strings.Contains(start, "cpu_package") {
				t.Errorf("the program must convert and start the packages the portable files import, and no other:\n%s", start)
			}
		})
	}
}

// A package on the list that says which features the processor has takes its portable file, though it holds no assembly and imports
// none, and what imports it does not follow. The module then runs its Go, as on a processor without them.
func TestPortableFilesSayTheFeatures(t *testing.T) {
	files := map[string]string{
		"app/go.mod":  "module example.com/app\n\ngo 1.23\n\nrequire example.com/vm v0.0.0\n\nreplace example.com/vm => ../vm\n",
		"app/main.go": "package main\n\nimport \"example.com/vm\"\n\nfunc main() { println(vm.Run()) }\n",
		"vm/go.mod":   "module example.com/vm\n\ngo 1.23\n",
		"vm/run.go": "package vm\n\nimport (\n\t\"example.com/vm/code\"\n\t\"example.com/vm/platform\"\n\t\"example.com/vm/stat\"\n)\n\n" +
			"func Run() uint64 {\n\tif platform.Features != 0 {\n\t\treturn code.Enter()\n\t}\n\n\treturn stat.Inode()\n}\n",
		"vm/code/enter_amd64.go":        "package code\n\nfunc enter() uint64\n",
		"vm/code/enter_amd64.s":         "TEXT ·enter(SB), 4, $0-8\n\tRET\n",
		"vm/code/code.go":               "package code\n\nfunc Enter() uint64 { return other() }\n",
		"vm/code/other_amd64.go":        "package code\n\nfunc other() uint64 { return enter() }\n",
		"vm/code/other_none.go":         "//go:build !amd64\n\npackage code\n\nfunc other() uint64 { panic(\"no code for this processor\") }\n",
		"vm/platform/features_amd64.go": "package platform\n\nvar Features = read()\n\nfunc read() uint64 { return 1 }\n",
		"vm/platform/features_none.go":  "//go:build !amd64\n\npackage platform\n\nconst Features uint64 = 0\n",
		// This one imports the features and has a file for other processors that answers less.
		"vm/stat/stat.go":       "package stat\n\nimport \"example.com/vm/platform\"\n\nfunc Inode() uint64 { return inode() + uint64(platform.Features) }\n",
		"vm/stat/stat_amd64.go": "package stat\n\nfunc inode() uint64 { return 2 }\n",
		"vm/stat/stat_none.go":  "//go:build !amd64\n\npackage stat\n\nvar zero = make([]byte, 0)\n\nfunc inode() uint64 { return uint64(len(zero)) }\n",
	}

	const says = "example.com/vm/platform: it says which features the processor has, and with them whether assembly runs; go2cs uses the module's portable Go files (features_none.go)"

	for _, listed := range []bool{true, false} {
		t.Run(fmt.Sprintf("listed %t", listed), func(t *testing.T) {
			listPortable(t, "example.com/vm", "", "code", "platform", "stat")

			if listed {
				previous := portableFeatures
				portableFeatures = []string{"example.com/vm/platform"}
				t.Cleanup(func() { portableFeatures = previous })
			}

			out, stdout, stderr := convertModuleFiles(t, files)

			converted := func(path string) bool {
				return fileExists(filepath.Join(out, "pkg", "example.com", "vm", filepath.FromSlash(path)))
			}

			if converted("platform/features_none.cs") != listed || converted("platform/features_amd64.cs") == listed || strings.Contains(stdout, says) != listed {
				t.Errorf("platform must take its portable file where the list names it, and say so:\n%s", stdout)
			}

			if !converted("code/other_none.cs") || strings.Contains(stderr, diagnosticAsmStubUnforwarded) {
				t.Errorf("code must convert without its assembly:\n%s\n%s", stdout, stderr)
			}

			if !converted("stat/stat_amd64.cs") || converted("stat/stat_none.cs") {
				t.Error("a package that imports the features must keep the target's file")
			}
		})
	}
}

// A module that only the program's tests import is read for portable files as the others are, and so are the tests that
// go with the program's own.
func TestPortableFilesOfATestClosure(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: loads a module")
	}

	isolateConverterPathGlobals(t)
	listPortable(t, "example.com/asmlib", "", "internal/bits")
	listPortable(t, "example.com/app", "", "enter")

	files := followFixture()
	files["app/main.go"] = "package main\n\nfunc main() { println(half(4)) }\n"
	files["app/half_amd64.go"] = "package main\n\nfunc half(x uint64) uint64\n"
	files["app/half_amd64.s"] = "TEXT ·half(SB), 4, $0-16\n\tMOVQ x+0(FP), AX\n\tSHRQ $1, AX\n\tMOVQ AX, ret+8(FP)\n\tRET\n"
	files["app/half_others.go"] = "//go:build !amd64\n\npackage main\n\nfunc half(x uint64) uint64 { return x / 2 }\n"
	files["app/enter.go"] = "package main\n\nimport (\n\t\"os\"\n\t_ \"unsafe\"\n\n\t_ \"example.com/app/enter\"\n)\n\n" +
		"//go:linkname enter example.com/app/enter.enter\nfunc enter() uint64\n\nfunc init() {\n\tif len(os.Args) > 99 {\n\t\tenter()\n\t}\n}\n"
	// The portable choice of this package only leaves its assembly out, and the program's linkname needs that on Go's side.
	files["app/enter/doc.go"] = "package enter\n"
	files["app/enter/enter_amd64.go"] = "package enter\n\nfunc enter() uint64\n"
	files["app/enter/enter_amd64.s"] = "TEXT ·enter(SB), 4, $0-8\n\tMOVQ $5, ret+0(FP)\n\tRET\n"
	files["app/half_amd64_test.go"] = "package main\n\nimport \"testing\"\n\nfunc TestAssembly(t *testing.T) {}\n"
	files["app/half_others_test.go"] = "//go:build !amd64\n\npackage main\n\nimport (\n\t\"testing\"\n\n\t\"example.com/asmlib\"\n)\n\n" +
		"func TestHalf(t *testing.T) {\n\tif half(4) != 2 || asmlib.Count(7) != 3 {\n\t\tt.Fatal()\n\t}\n}\n"

	root := t.TempDir()

	for name, content := range files {
		writeModuleFile(t, filepath.Join(root, filepath.FromSlash(name)), content)
	}

	// The module is reached through a link, as every temporary directory of macOS is. Windows gives the right to make one
	// to few accounts, and has no PWD to go wrong.
	if runtime.GOOS != "windows" {
		link := filepath.Join(t.TempDir(), "link")

		if err := os.Symlink(root, link); err != nil {
			t.Fatal(err)
		}

		root = link
	}

	options := godebugTestOptions()
	options.goPath = build.Default.GOPATH
	options.go2csPath = filepath.Join(root, "runtime")
	options.recurseOutputRoot = filepath.Join(root, "out")
	options.recurse = true
	options.targetPlatform = "linux/amd64"
	options.indentSpaces = 4
	build.Default.GOROOT = options.goRoot
	t.Cleanup(resetPortablePackages)

	converter := NewModuleConverter(options)
	converter.includeTestClosure = true

	if err := converter.ConvertModule(filepath.Join(root, "app")); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	for _, path := range []string{"example.com/app", "example.com/app/enter", "example.com/asmlib/internal/bits", "example.com/asmlib"} {
		if portablePackages[path] == nil {
			t.Errorf("%s must convert from portable files", path)
		}
	}

	if !converter.graph.Contains("example.com/asmlib/internal/slow") {
		t.Error("a package only a test module's portable files import must convert")
	}

	// Go's own side of the comparison: the program's test passes with its portable files and no assembly.
	overlay, remove, err := portableOracleOverlay()
	defer remove()

	if err != nil || overlay == "" {
		t.Fatalf("overlay %q, %v", overlay, err)
	}

	if runtime.GOARCH != "amd64" {
		return // the overlay is linux/amd64's
	}

	options.targetPlatform = runtime.GOOS + "/amd64"
	output, err := runCommandWithTimeoutEnv(5*time.Minute, filepath.Join(root, "app"), options, []string{"GOFLAGS="}, "go", "test", "-overlay", overlay, "-v", ".")

	if err != nil || !strings.Contains(output, "PASS: TestHalf") || strings.Contains(output, "TestAssembly") {
		t.Errorf("go test must run the portable files' test alone (%v):\n%s", err, output)
	}
}

func TestSelectedEverywhere(t *testing.T) {
	for _, test := range []struct{ source, want string }{
		{"// Copyright\n\n//go:build !amd64\r\n// +build !amd64\n\npackage p\n\n//go:build stays\n", "// Copyright\n\n//go:build gc\r\n//\n\npackage p\n\n//go:build stays\n"},
		// The line gives the file its language version, which stays.
		{"//go:build !amd64 && go1.22\n\npackage p\n", "//go:build go1.22\n\npackage p\n"},
	} {
		if got := string(selectedEverywhere([]byte(test.source))); got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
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
