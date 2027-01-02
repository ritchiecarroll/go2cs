// rangeFuncLowering_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards which range-over-func loops the converter lowers to a call of the iterator, and the form of
// the lowered loop (rangeFuncLowering.go). What a lowered loop DOES is the behavioral rows' subject
// (RangeFuncOracle runs Go's own tests of the statement); this pins the decision and its spelling:
//
//   - a loop whose body runs to its end, breaks, continues or returns is lowered;
//   - so is one whose body leaves it by a `goto` or by a `break` or `continue` with a label: the jump
//     stores Go's code for it, and the check after each call ends it or passes it outward;
//   - a loop with a `defer` in its body stays a foreach over a coroutine, and says so;
//   - a loop whose body can park stays one too: a channel operation, a `select` with no default, a
//     call of a parking function of the standard library, or a call of a function of the package
//     that reaches one;
//   - a `go` statement, a function literal and a `select` with a default do not make a body park;
//   - a function with unnamed results declares the temporaries a lowered `return` stores into ahead
//     of its frame when it defers, and the frame's catch arm returns them;
//   - the lowering's own temporaries are not refused as names spelled with a marker letter, and a
//     package's own name spelled like one beside a lowered loop still is, counted once.
package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

// convertRangeFuncLoweringFixture converts the one fixture the test reads and returns its emitted C#.
func convertRangeFuncLoweringFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/rangefunclowering\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"
	"sync"
	"time"
)

func count(yield func(int) bool) {
	for i := 0; i < 3; i++ {
		if !yield(i) {
			return
		}
	}
}

// LOWERED - the body runs to its end.
func sum() int {
	total := 0

	for i := range count {
		total += i
	}

	return total
}

// LOWERED - break, continue and a return of a value from a function with an unnamed result.
func first() int {
	for i := range count {
		if i == 0 {
			continue
		}

		if i == 2 {
			break
		}

		return i
	}

	return -1
}

// KEPT - a defer in the body runs when the function returns, which a lambda cannot hold.
func deferring() {
	for i := range count {
		defer fmt.Println(i)
	}
}

// KEPT - a channel send can park.
func sending(ch chan int) {
	for i := range count {
		ch <- i
	}
}

// KEPT - a select with no default can park.
func selecting(ch chan int) {
	for range count {
		select {
		case <-ch:
		}
	}
}

func nap() {
	time.Sleep(time.Millisecond)
}

// KEPT - the body calls a function of this package that reaches a parking call.
func napping() {
	for range count {
		nap()
	}
}

// KEPT - the body calls a parking method of the standard library.
func waiting(wg *sync.WaitGroup) {
	for range count {
		wg.Wait()
	}
}

// LOWERED - what a go statement or a function literal holds runs elsewhere or later.
func spawning(ch chan int) {
	for i := range count {
		go func() { ch <- i }()

		later := func() { ch <- i }
		_ = later
	}
}

// LOWERED - a select with a default never waits.
func polling(ch chan int) int {
	seen := 0

	for range count {
		select {
		case v := <-ch:
			seen += v
		default:
		}
	}

	return seen
}

// LOWERED - a continue and a break of the outer loop from the inner one, and a jump to a label of the function.
func jumping() int {
	total := 0
Outer:
	for i := range count {
		for j := range count {
			if j == 1 {
				continue Outer
			}

			if i == 2 {
				break Outer
			}

			if i+j == 9 {
				goto Done
			}

			total += i + j
		}
	}
Done:
	return total
}

// LOWERED, in a deferring function with an unnamed result.
func framed() int {
	defer func() { recover() }()

	for i := range count {
		return i
	}

	return -1
}

func main() {
	fmt.Println(sum(), first(), polling(nil), framed(), jumping())
	deferring()
	sending(nil)
	selecting(nil)
	napping()
	waiting(nil)
	spawning(nil)
}
`)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	converter := NewModuleConverter(options)

	if err := converter.ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	return readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "rangefunclowering", "main.cs"))
}

// TestRangeOverFuncLoweringDecision pins which loops are lowered, which are kept and why, and the lowered form.
func TestRangeOverFuncLoweringDecision(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	mainCs := convertRangeFuncLoweringFixture(t)
	state := "range" + TempVarMarker + "1"
	next := "next" + TempVarMarker + "1"
	result := "ret" + TempVarMarker + "1"

	// LOWERED - the whole form, once.
	sum := emittedFuncBody(t, mainCs, "sum")

	for _, want := range []string{
		"// for i := range count",
		"var " + state + " = new golib.RangeFuncState();",
		`count([GoFunc("sum-range1")] (nint i) => {`,
		state + ".Enter();",
		"return " + state + ".Continue();",
		state + ".Exit();",
	} {
		if !strings.Contains(sum, want) {
			t.Errorf("sum: the lowered loop is missing %q:\n%s", want, sum)
		}
	}

	if strings.Contains(sum, "foreach") {
		t.Errorf("sum: a loop whose body runs to its end kept a foreach:\n%s", sum)
	}

	// LOWERED - break and continue answer through the state, and a return stores its value first.
	first := emittedFuncBody(t, mainCs, "first")

	for _, want := range []string{
		"nint " + result + " = default;",
		"return " + state + ".Continue();",
		"return " + state + ".Break();",
		result + " = i;",
		next + " = -1;",
		"if (" + next + " == -1) {",
		"return " + result + ";",
	} {
		if !strings.Contains(first, want) {
			t.Errorf("first: the lowered loop is missing %q:\n%s", want, first)
		}
	}

	// KEPT - each for its reason.
	kept := map[string]string{
		"deferring": rangeFuncKeptDefer,
		"sending":   rangeFuncKeptPark,
		"selecting": rangeFuncKeptPark,
		"napping":   rangeFuncKeptPark,
		"waiting":   rangeFuncKeptPark,
	}

	for name, reason := range kept {
		body := emittedFuncBody(t, mainCs, name)

		if !strings.Contains(body, "foreach (") || strings.Contains(body, "RangeFuncState") {
			t.Errorf("%s: expected the loop to stay a foreach (%s):\n%s", name, reason, body)
		}

		if !strings.Contains(body, "// range over func on a coroutine: "+reason) {
			t.Errorf("%s: the kept loop does not say why (%s):\n%s", name, reason, body)
		}

		// The iterator is told a panic in the body from a break: the loop's own object, its filter, and the re-raise.
		loop := "loop" + TempVarMarker + "1"

		for _, want := range []string{"var " + loop + " = new golib.RangeFuncLoop();", "try { foreach (", ", " + loop + ")) {", "} } catch (Exception ᒐe) when (" + loop + ".Unwinds(ᒐe)) { throw; }"} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: the kept loop is missing %q:\n%s", name, want, body)
			}
		}
	}

	// LOWERED - what does not make a body park.
	for _, name := range []string{"spawning", "polling"} {
		body := emittedFuncBody(t, mainCs, name)

		if strings.Contains(body, "foreach") || !strings.Contains(body, "RangeFuncState") {
			t.Errorf("%s: expected the loop to be lowered:\n%s", name, body)
		}
	}

	// LOWERED - a jump out of the body. The outer loop is level 1, so its continue is code 1 and its break code 2.
	// Done is the function's second label, and a goto takes the last of a label's three codes: -1 - 3*2 + 2.
	jumping := emittedFuncBody(t, mainCs, "jumping")
	inner := "range" + TempVarMarker + "2"

	for _, want := range []string{
		"// Outer: for i := range count",
		next + " = 1;",
		next + " = 2;",
		next + " = -5;",
		"return " + inner + ".Break();",
		"if (" + next + " < 0) {",
		"if (" + next + " == 1) {",
		"return " + state + ".Continue();",
		"if (" + next + " == 2) {",
		"return " + state + ".Break();",
		"if (" + next + " == -5) {",
		next + " = 0;",
		"goto Done;",
	} {
		if !strings.Contains(jumping, want) {
			t.Errorf("jumping: the lowered loops are missing %q:\n%s", want, jumping)
		}
	}

	for _, unwanted := range []string{"foreach", "Outer:\n", "Outer:\r", "goto break_Outer", "goto continue_Outer"} {
		if strings.Contains(strings.ReplaceAll(jumping, "// Outer:", ""), unwanted) {
			t.Errorf("jumping: the lowered loops still hold %q:\n%s", unwanted, jumping)
		}
	}

	// A deferring function: the result temporary is declared ahead of the frame and the catch arm returns it.
	framed := emittedFuncBody(t, mainCs, "framed")
	declared := strings.Index(framed, "nint "+result+" = default;")
	frame := strings.Index(framed, "try")

	if declared < 0 || frame < 0 || declared > frame {
		t.Errorf("framed: expected `nint %s = default;` ahead of the frame's try:\n%s", result, framed)
	}

	if !strings.Contains(framed, GoFrameVar+".Capture(); return "+result+"; }") {
		t.Errorf("framed: expected the catch arm to return %s:\n%s", result, framed)
	}
}

// The marker refusal (markerGlyphRefusal.go) reads every name the package defines, and the lowering defines its
// temporaries (seqᴛ1, rangeᴛ1 and the rest), each spelled with ᴛ, in the same table. They are names go2cs generated,
// so they are not refused; a name the package itself spells that way beside a lowered loop still is, and the count the
// diagnostic reports is the package's names alone.
func TestRangeFuncTemporariesAreNotRefusedAsMarkers(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: loads the fixture package via go/packages")
	}

	// The yield call takes a form no C# iterator says, so the loop over count stays lowered (pullIterator.go).
	const source = "package m\n\nimport \"iter\"\n\n" +
		"func count(n int) iter.Seq[int] {\n\treturn func(yield func(int) bool) {\n\t\tfor i := range n {\n" +
		"\t\t\tif more := yield(i); !more {\n\t\t\t\treturn\n\t\t\t}\n\t\t}\n\t}\n}\n\n" +
		"func Sum(n int) int {\n\ttotal := 0\n\tfor i := range count(n) {\n\t\ttotal += i\n\t}\n\treturn total\n}\n"

	refuse := func(source string) *markerGlyphRefusal {
		t.Helper()

		pkg, counts := lowerRangeFuncSource(t, source)

		if counts.lowered != 1 {
			t.Fatalf("want the one loop lowered, got %d", counts.lowered)
		}

		// The lowering's temporaries are in the table the refusal reads, spelled with a marker letter: without the
		// exemption they would be refused.
		temporaries := 0

		for ident := range pkg.TypesInfo.Defs {
			if ident != nil && isRangeFuncDef(ident) && strings.Contains(ident.Name, TempVarMarker) {
				temporaries++
			}
		}

		if temporaries == 0 {
			t.Fatal("the lowering defined no temporary spelled with " + TempVarMarker + "; the test reads nothing")
		}

		return refuseMarkerGlyphIdentifiers(pkg)
	}

	if refusal := refuse(source); refusal != nil {
		t.Fatalf("the lowering's own temporaries were refused: %v", refusal.sites)
	}

	declared := strings.Replace(source, "\ttotal := 0\n", "\ttotal := 0\n\tseq"+TempVarMarker+"1 := 5\n\ttotal += seq"+TempVarMarker+"1\n", 1)
	refusal := refuse(declared)

	if refusal == nil {
		t.Fatal("a seq" + TempVarMarker + "1 the package declares beside a lowered loop was not refused")
	}

	if len(refusal.sites) != 1 || !strings.HasPrefix(refusal.sites[0].text, "example.com/m.seq"+TempVarMarker+"1 ") {
		t.Errorf("want one refusal, the package's seq%s1; got %v", TempVarMarker, refusal.sites)
	}

	if !strings.Contains(refusal.Error(), "declares 1 identifier(s)") {
		t.Errorf("want the count to say 1: %s", refusal.Error())
	}
}

// lowerRangeFuncSource loads one package, m.go holding source, lowers it as a conversion does, and answers the package
// and the lowering's counts.
func lowerRangeFuncSource(t *testing.T, source string) (*packages.Package, rangeFuncCounts) {
	t.Helper()

	dir := t.TempDir()
	writeModuleFiles(t, dir, map[string]string{"go.mod": "module example.com/m\n\ngo 1.23\n", "m.go": source})

	loaded, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: dir}, ".")

	if err != nil || len(loaded) != 1 || len(loaded[0].Errors) > 0 {
		t.Fatalf("load: %v %v", err, loaded)
	}

	return loaded[0], lowerRangeFuncLoopsInLoad(loaded)[loaded[0]]
}

// A range over a value of a type parameter's type is kept on the coroutine, and the summary line counts it under
// "other" when the type parameter's type set is a function's; a range over one whose type set is a slice's is not a
// range over a function and is counted in no number.
func TestRangeOverATypeParameterValueCountsAsKeptOther(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: loads the fixture package via go/packages")
	}

	_, counts := lowerRangeFuncSource(t, "package m\n\n"+
		"type seq interface{ ~func(func(int) bool) }\n\n"+
		"func Each[S ~func(func(int) bool)](s S) int {\n\ttotal := 0\n\tfor v := range s {\n\t\ttotal += v\n\t}\n\treturn total\n}\n\n"+
		"func Embedded[S seq](s S) int {\n\ttotal := 0\n\tfor v := range s {\n\t\ttotal += v\n\t}\n\treturn total\n}\n\n"+
		"func Sum[S ~[]int](s S) int {\n\ttotal := 0\n\tfor _, v := range s {\n\t\ttotal += v\n\t}\n\treturn total\n}\n")

	if counts.lowered != 0 {
		t.Errorf("want no loop lowered, got %d", counts.lowered)
	}

	if other := counts.kept[rangeFuncKeptOther]; other != 2 {
		t.Errorf("want the two ranges over a function-typed type parameter counted under other, got %d", other)
	}

	if kept := counts.kept[rangeFuncKeptDefer] + counts.kept[rangeFuncKeptPark]; kept != 0 {
		t.Errorf("want no loop kept for a defer or a park, got %d", kept)
	}
}

// `for x = range seq` assigns to x before the state check, as Go's rewrite does: a seq that goes on after the loop ended has
// changed x by the time its call panics. The row RangeFuncAssignVars (goeson.go) has the output.
func TestARangeOverFuncAssignsBeforeTheCheck(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

func seq(yield func(int) bool) { yield(1) }

func main() {
	var x int
	for x = range seq {
		break
	}
	println(x)
}
`)

	cs := strings.Join(strings.Fields(readGenerated(t, filepath.Join(convertFieldAccessModule(t, root), "main.cs"))), " ")
	parameter, state := "p"+TempVarMarker+"1", "range"+TempVarMarker+"1"

	if want := "x = " + parameter + "; " + state + ".Enter(); return " + state + ".Break();"; !strings.Contains(cs, want) {
		t.Errorf("want %q in:\n%s", want, cs)
	}
}

// TestPullLiteralKeptAsLambdaKeepsNoInlining pins the no-inlining mark of a literal that qualifies to be a C#
// iterator and is still written as a lambda, here for the span its string local is held in: runtime.Caller(1) in a
// function it calls reads its frame. Only the iterator form, whose method is never on a stack, goes without it.
func TestPullLiteralKeptAsLambdaKeepsNoInlining(t *testing.T) {
	isolateConverterPathGlobals(t)

	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/pullmark\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"
	"iter"
	"runtime"
)

func where() int {
	_, _, line, _ := runtime.Caller(1)
	return line
}

func Held(raw []byte) iter.Seq[int] {
	return func(yield func(int) bool) {
		key := string(raw)
		if key == "abc" {
			fmt.Println(len(key))
		}
		if !yield(where()) {
			return
		}
	}
}

func Plain() iter.Seq[int] {
	return func(yield func(int) bool) {
		if !yield(where()) {
			return
		}
	}
}

func main() {
	for line := range Held([]byte("abc")) {
		fmt.Println(line)
	}
	for line := range Plain() {
		fmt.Println(line)
	}
}
`)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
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

	mainCs := readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "pullmark", "main.cs"))

	for _, want := range []string{
		`[MethodImpl(MethodImplOptions.NoInlining), GoFunc("Held.func1")] (`,
		`[GoFunc("Plain.func1")] IEnumerable<`,
	} {
		if !strings.Contains(mainCs, want) {
			t.Errorf("emitted main.cs lacks %q:\n%s", want, mainCs)
		}
	}
}
