// knownIssueEmissionPins_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// Residual pins for three documented divergences whose cause is an emitted form. Each test asserts the form the
// converter writes today, the form that gives the wrong answer, and fails when that form changes. A failure here is
// the signal to re-measure the shape against go run and, if Go's answer is now given, retire the entry and turn the
// test around. Neither form is a refusal: the converted program compiles and runs, with a different value.
const knownIssueEmissionFixture = `package kip

var g int

func bump() int { g++; return g }

func pick(a, b int) int { return a*10 + b }

func useBool(a bool, b int) int { return b }

func two() (int, int) { g++; return 1, 2 }

func sum(a, b int) int { g++; return a + b }

func use(a, b int) int { return a + b }

// K18 form 1: a package-level initializer.
var x = pick(g, bump())

// K18 form 2: a switch case expression.
func caseExpr() int {
	g = 0
	switch 1 {
	case pick(g, bump()):
		return 1
	default:
		return 0
	}
}

// Formerly K18 form 3, a multi-value call spread into a call that is an operand: cured by C2's spread chain
// (769bb7ecd3), so it is a second control below.
func multi() int {
	g = 0
	y := g + sum(two())
	return y
}

// K18 form 5: a comparison that can panic before a call.
func comparison(a, b any) int {
	return useBool(a == b, bump())
}

// K18, cured: an operand that can panic before a call.
func division(zero int) int {
	return use(1/zero, bump())
}

// K18 control: a plain operand read before a call in an assignment, which the converter hoists.
func control() int {
	g = 0
	var y int
	y = g + bump()
	return y
}

type FileMode uint32

// L21: an untyped constant left shift that takes a named integer type from its context.
func bit(m FileMode, i int) bool {
	return m&(1<<uint(32-1-i)) != 0
}
`

func convertKnownIssueEmissionFixture(t *testing.T) string {
	t.Helper()

	return readGenerated(t, filepath.Join(convertKnownIssueModule(t, "kip", map[string]string{"kip.go": knownIssueEmissionFixture}), "kip.cs"))
}

// convertKnownIssueModule converts the module example.com/<name> made of files and returns the directory its main
// package was written to.
func convertKnownIssueModule(t *testing.T, name string, files map[string]string) string {
	t.Helper()
	isolateConverterPathGlobals(t)
	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/"+name+"\n\ngo 1.23\n")

	for file, source := range files {
		writeModuleFile(t, filepath.Join(appDir, file), source)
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
		targetPlatform:      "linux/amd64",
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	return filepath.Join(options.go2csPath, "src", "example.com", name)
}

// docs/KnownIssues.md, "operand order": Go evaluates every call in an expression before it reads a plain operand,
// and the converter hoists calls to keep that order, but a comparison of two interface values that panics does so ahead of
// a later call. A package-level initializer, a case expression and a division kept C#'s order too until #75, and
// `y := g + sum(two())` until C2's spread chain (769bb7ecd3): they are controls here, and CaseAndPackageOperandOrder and
// RetiredLimitationShapes compare them with go run.
func TestKnownIssueOperandOrderKeptFormsStayUnhoisted(t *testing.T) {
	emitted := convertKnownIssueEmissionFixture(t)

	kept := []struct{ form, line string }{
		{"a comparison that can panic before a call", "return useBool(AreEqual(a, b), bump());"},
	}

	for _, k := range kept {
		if !strings.Contains(emitted, k.line) {
			t.Errorf("K18 %s is no longer emitted in C#'s order (%q missing): re-measure it against go run and, if Go's order now holds, retire it from docs/KnownIssues.md and this test", k.form, k.line)
		}
	}

	// The controls: the converter's ordinary hoist, so a change in the fixture or the walk shows here and not as a
	// false cure of the form above. The first is a plain call beside a read in an assignment; the second is the spread form
	// C2's chain cured; the others are the forms #75 cured. Each line is matched whole, so one control cannot stand in for
	// another.
	controls := []struct{ form, line string }{
		{"the assignment", `(?m)^\s*var evalᴛ1 = bump\(\);\r?$`},
		{"the assignment", `(?m)^\s*y = g \+ evalᴛ1;\r?$`},
		{"the spread call beside a read", `(?m)^\s*var evalᴛ1 = sum\(ᴛ1, ᴛ2\);\r?$`},
		{"the spread call beside a read", `(?m)^\s*nint y = g \+ evalᴛ1;\r?$`},
		{"the package-level initializer", `(?m)^internal static nint evalᴛ1ʗ = bump\(\);\r?\ninternal static nint x = pick\(g, evalᴛ1ʗ\);\r?$`},
		{"the case expression", `(?m)^\s*case var ᴛ when \(\(bump\(\)\) is var evalᴛ1 && ᴛ == pick\(g, evalᴛ1\)\): \{\r?$`},
		{"the division", `(?m)^\s*var evalᴛ1 = bump\(\);\r?\n\s*return use\(1 / zero, evalᴛ1\);\r?$`},
	}

	for _, c := range controls {
		if !regexp.MustCompile(c.line).MatchString(emitted) {
			t.Errorf("the control %s is not hoisted (%s missing); the fixture no longer measures the hoist:\n%s", c.form, c.line, emitted)
		}
	}
}

// L21, cured (claude/r-named-shift; docs/Limitations.md, under the issues of older versions): an untyped constant
// shifted by a non-constant count in a NAMED integer context takes golib's guard of the underlying basic and converts
// to the named type, so a count of 32 or more gives 0 and a negative count panics, as in Go. Before the cure the
// converter re-typed the constant through uint32 and shifted with C#'s operator, which masks its count at 32. This
// was P5's pin of that emission, flipped by the cure; the behavioral row NamedContextUntypedShift holds the values.
func TestUntypedShiftInANamedContextTakesTheGuard(t *testing.T) {
	emitted := convertKnownIssueEmissionFixture(t)
	const guarded = "(FileMode)(((uint32)1).Lsh((nuint)(32 - 1 - i)))"
	const masking = "(FileMode)((uint32)1 << (int)((nuint)(32 - 1 - i)))"

	if !strings.Contains(emitted, guarded) {
		t.Errorf("the untyped shift in a FileMode context no longer takes the guard (%q missing):\n%s", guarded, emitted)
	}

	if strings.Contains(emitted, masking) {
		t.Errorf("the untyped shift in a FileMode context is C#'s masking shift again (%q present):\n%s", masking, emitted)
	}
}

// A constant computed from literals and shifted by a bounded count takes the named context's underlying type before C#
// shifts it: `6 / 2 << (n & 63)` was an int shift, 24 where Go gives 103079215104 at 35. One constant in parentheses does
// so in every context.
func TestComputedConstantShiftedInANamedContextTakesItsType(t *testing.T) {
	dir := convertKnownIssueFixture(t, "example.com/namedshift", map[string]string{"main.go": `package main

import "fmt"

type size int64
type flags uint32

const bias = 1023

func main() {
	n := uint(len("0123456789"))
	var a size = 6 / 2 << (n & 63)
	var b flags = (4 - 1) << (n & 31)
	var c size = -7 / 2 >> (n & 63)
	var d size = 1 << (n & 63)
	var e size = (3 &^ 2) << (n & 63)
	var f size = (bias + 1) << (n & 31)
	fmt.Println(a, b, c, d, e, f, any(size(5%3<<(n&63))))

	var g size = (5) << (n & 63)
	h := (-5) << (n & 63)
	i := (bias) << n
	j := 5 << (n & 7)
	fmt.Println(g, h, i, j)
}
`})

	mainCs := readGenerated(t, filepath.Join(dir, "main.cs"))

	for _, want := range []string{
		"size a = (size)((int64)(6 / 2) << (int)(n & 63));",
		"flags b = (flags)((uint32)(4 - 1) << (int)(n & 31));",
		"size c = (size)((int64)(-7 / 2) >> (int)(n & 63));",
		"size f = (size)((int64)(bias + 1) << (int)(n & 31));",
		"(size)((int64)(5 % 3) << (int)(n & 63))",
		// Parentheses around one constant mean nothing.
		"size g = (size)((int64)(5) << (int)(n & 63));",
		"nint h = (nint)(-5) << (int)(n & 63);",
		"nint i = (nint)(bias) << (int)(n);",
		// Controls: a single literal had its type before, and a bitwise operator over constants casts itself.
		"nint j = 5 << (int)(n & 7);",
		"size d = (size)((int64)1 << (int)(n & 63));",
		"size e = (((size)(3 & ~2)) << (int)(n & 63));",
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("missing %q in:\n%s", want, mainCs)
		}
	}
}

// docs/KnownIssues.md, "Another package's unexported interface method, met through an embedded struct, is refused":
// one shape in that entry converts and runs with a different answer, and the refusal does not cover it. A type assertion
// to an interface that another package does not export, met through an embedded struct, reads false: no record can name the
// interface (lib.hidden below, asserted in lib against an any). go run prints "hidden: true", the converted program
// "hidden: false". The assertion to the exported lib.I read false too until 2026-12-22 (claude/c4-sealed-through-embed),
// and U is now recorded against it where U is declared.
//
// The module holds a second shape of that entry, cured on 2026-12-22 (claude/p2-sealed-interface-value): a sealed marker
// whose Go body has an effect was skipped (0 marks where Go counts 1), and is now recorded with the method it calls.
var knownIssueForeignMarkerModule = map[string]string{
	"lib/lib.go": `package lib

type I interface{ m() }

type T struct{}

func (T) m() {}

func Is(x any) bool {
	_, ok := x.(I)
	return ok
}

type hidden interface{ m() }

func IsHidden(x any) bool {
	_, ok := x.(hidden)
	return ok
}

var Count int

type Sealed interface{ mark() }

type Marker struct{}

func (Marker) mark() { Count++ }

func Use(s Sealed) { s.mark() }
`,
	"main.go": `package main

import "example.com/kipmark/lib"

type U struct{ lib.T }

type S struct{ lib.Marker }

func main() {
	println("assertion:", lib.Is(U{}))
	println("hidden:", lib.IsHidden(U{}))
	lib.Use(S{})
	println("marker count:", lib.Count)
}
`,
}

// The emission half: S is recorded against lib.Sealed with the mark it promotes, and U against lib.I and not lib.hidden.
func TestKnownIssueForeignUnexportedMethodRecordsNoUnexportedInterface(t *testing.T) {
	out := convertKnownIssueModule(t, "kipmark", knownIssueForeignMarkerModule)
	info := readGenerated(t, filepath.Join(out, "package_info.cs"))

	if !regexp.MustCompile(`(?m)^\[assembly: GoImplement<S, [\w.]*\blib_package\.Sealed>\]\r?$`).MatchString(info) {
		t.Errorf("S is not recorded against lib.Sealed:\n%s", info)
	}

	if !strings.Contains(info, `[assembly: GoForeignPromotion(typeof(S), "mark", "Marker")]`) {
		t.Errorf("the mark S promotes is not recorded, and its body has an effect, so the adapter's stand-in skips it:\n%s", info)
	}

	if !regexp.MustCompile(`(?m)^\[assembly: GoImplement<U, [\w.]*\blib_package\.I>\]\r?$`).MatchString(info) {
		t.Errorf("U is not recorded against lib.I, so an assertion does not find it:\n%s", info)
	}

	if strings.Contains(info, "lib_package.hidden") {
		t.Errorf("a record names lib's unexported interface: re-measure the assertion to it against go run and, if it reads true, retire that line of the KnownIssues entry and this arm:\n%s", info)
	}
}

// The run half, opt-in with the other build arms (GO2CS_INLINE_BUILD=1, since it builds golib): the converted program
// prints the one answer that differs from Go's, and the marker's count.
func TestKnownIssueForeignUnexportedMethodRunsWithTheDisclosedAnswers(t *testing.T) {
	dotnet := requireInlineBuild(t)
	out := convertKnownIssueModule(t, "kipmark", knownIssueForeignMarkerModule)

	if got, want := runKnownIssueModule(t, dotnet, out), "assertion: true\nhidden: false\nmarker count: 1\n"; got != want {
		t.Errorf("the converted program now prints %q where it printed %q (Go prints \"hidden: true\"): if that assertion now matches Go, retire that part of the KnownIssues entry and turn this arm into Go's answer", got, want)
	}
}

// A type with unexported methods of one name from two other packages: mixed has hub's seal and lib's, and the assertions to
// lib.Sealed find it, by value and by pointer. The pointer was missed where the run-time library met hub's method first,
// since only a conversion recorded it; the declaration of mixed does now (sealedThroughEmbed.go).
var twoSealsModule = map[string]string{
	"lib/lib.go": `package lib

type Sealed interface {
	Dec() string
	seal() string
}

type V struct{}

func (V) Dec() string  { return "dec" }
func (V) seal() string { return "lib" }

func Is(v any) bool {
	_, ok := v.(Sealed)
	return ok
}
`,
	"hub/hub.go": `package hub

import "example.com/kiseals/lib"

type Own struct{ lib.Sealed }

func (Own) seal() string { return "hub" }

type Sealer interface{ seal() string }

func Seal(s Sealer) string { return s.seal() }
`,
	"main.go": `package main

import (
	"example.com/kiseals/lib"
	"example.com/kiseals/hub"
)

type mixed struct {
	hub.Own
	lib.Sealed
}

func main() {
	m := mixed{hub.Own{Sealed: lib.V{}}, lib.V{}}
	println("value:", lib.Is(m), "pointer:", lib.Is(&m), hub.Seal(&m))
}
`,
}

// The emission half: mixed is recorded against lib.Sealed as a value and by its pointer, and its pointer against hub.Sealer.
func TestTwoUnexportedMethodsOfOneNameRecordThePointer(t *testing.T) {
	out := convertKnownIssueModule(t, "kiseals", twoSealsModule)
	info := readGenerated(t, filepath.Join(out, "package_info.cs"))

	if !regexp.MustCompile(`(?m)^\[assembly: GoImplement<mixed, [\w.]*\blib_package\.Sealed>\(Promoted = true\)\]\r?$`).MatchString(info) {
		t.Errorf("mixed is not recorded against lib.Sealed:\n%s", info)
	}

	if !regexp.MustCompile(`(?m)^\[assembly: GoImplement<mixed, [\w.]*\bhub_package\.Sealer>\(Pointer = true\)\]\r?$`).MatchString(info) {
		t.Errorf("*mixed is not recorded against hub.Sealer:\n%s", info)
	}

	if !regexp.MustCompile(`(?m)^\[assembly: GoImplement<mixed, [\w.]*\blib_package\.Sealed>\(Pointer = true\)\]\r?$`).MatchString(info) {
		t.Errorf("*mixed is not recorded against lib.Sealed:\n%s", info)
	}
}

// The run half, opt-in as above.
func TestTwoUnexportedMethodsOfOneNameRunAsGo(t *testing.T) {
	dotnet := requireInlineBuild(t)
	out := convertKnownIssueModule(t, "kiseals", twoSealsModule)

	if got, want := runKnownIssueModule(t, dotnet, out), "value: true pointer: true hub\n"; got != want {
		t.Errorf("the converted program prints %q, and Go %q", got, want)
	}
}

// runKnownIssueModule builds the module convertKnownIssueModule wrote to out, runs its main and returns what it prints.
func runKnownIssueModule(t *testing.T, dotnet, out string) string {
	t.Helper()
	projects, err := filepath.Glob(filepath.Join(out, "*.csproj"))

	if err != nil || len(projects) != 1 {
		t.Fatalf("the conversion wrote %d project files for main, want 1 (%v)", len(projects), err)
	}

	buildCmd := exec.Command(dotnet, cgoBuildArgs(t, projects[0], runtime.GOOS, "")...)
	buildCmd.Env = append(os.Environ(), "DOTNET_CLI_TELEMETRY_OPTOUT=1", "DOTNET_NOLOGO=1", "MSBUILDDISABLENODEREUSE=1")

	if built, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("the converted module does not build, so nothing was measured: %v\n%s", err, lastLines(string(built), 40))
	}

	runCmd := exec.Command(dotnet, recurseBuiltProgram(t, out, projects[0]))
	runCmd.Env = append(os.Environ(), "DOTNET_CLI_TELEMETRY_OPTOUT=1", "DOTNET_NOLOGO=1")
	ran, err := runCmd.CombinedOutput()

	if err != nil {
		t.Fatalf("the converted program failed: %v\n%s", err, ran)
	}

	return strings.ReplaceAll(string(ran), "\r\n", "\n")
}
