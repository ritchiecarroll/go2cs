// spreadCalleeOrder_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the callee half of a multi-value spread (hoistSpreadCallee, operandOrder.go): Go evaluates a call's function
// value, and a method call's receiver, before its arguments, so pick()(g()) runs pick before g and mk().add(g()) runs
// mk before g. The spread hoists g()'s results ahead of the statement, so a callee or receiver that is itself a call is
// hoisted first, and a go or defer statement whose own call is the spread hoists it into the statement's prelude
// (beginSpreadCalleeOrder). A package-level initializer hoists it as a hidden static field ahead of the tuple field, or as
// a statement of a relocated var's init method. A function name, a func variable and a plain receiver keep the form they had. The
// behavioral project SpreadCalleeOrder runs the same shapes against go.

package main

import (
	"go/build"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

const spreadCalleeOrderFixture = `package main

import "fmt"

func pick() func(int, int) int {
	fmt.Println("pick")
	return func(a, b int) int { return a + b }
}

func g() (int, int) {
	fmt.Println("g")
	return 1, 2
}

func add(a, b int) int { return a + b }

type point struct{ x int }

func (p point) scaled(a, b int) int { return p.x * (a + b) }

func mk() point {
	fmt.Println("mk")
	return point{x: 3}
}

func pickV() func(int, int) {
	fmt.Println("pickV")
	return func(a, b int) { fmt.Println(a + b) }
}

func deferred() {
	defer pickV()(g())
}

func spawned() {
	go pickV()(g())
}

func main() {
	fmt.Println(pick()(g()))
	r := pick()(g())
	fmt.Println(r, mk().scaled(g()))
	fmt.Println((pick())(g()))
	h := add
	p := point{x: 2}
	fmt.Println(add(g()))
	fmt.Println(h(g()), p.scaled(g()))
}

var pv = pick()(g())

var pr = mk().scaled(g())

var pm = pick()(gl())

func gl() (int, int) { return later, later }

var later = 1
`

func convertSpreadCalleeOrderFixture(t *testing.T, source string) string {
	t.Helper()
	isolateConverterPathGlobals(t)

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/calleeorder\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), source)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{goRoot: goRoot, goPath: build.Default.GOPATH, go2csPath: filepath.Join(root, "out"), recurse: true,
		targetPlatform: runtime.GOOS + "/" + runtime.GOARCH, indentSpaces: 4, preferVarDecl: true, useChannelOperators: true}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	if err := NewModuleConverter(options).ConvertModule(appDir); err != nil {
		t.Fatalf("ConvertModule: %v", err)
	}

	cs := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "calleeorder", "main.cs")), "\r\n", "\n")

	// The pins test statement order, not nesting: a line's indentation depends on the function's frame layout (a deferring
	// function's body sits inside its GoFrame try), so it is dropped here and in the pins.
	return lineIndent.ReplaceAllString(cs, "\n")
}

var lineIndent = regexp.MustCompile(`\n[ \t]+`)

func TestSpreadEvaluatesACalleeOrReceiverThatCallsFirst(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, spreadCalleeOrderFixture)

	for _, want := range []string{
		// A callee that is a call: its value is hoisted before g()'s results, in an expression and a declaration.
		"var evalᴛ1 = pick();\nvar (ᴛ1, ᴛ2) = g();\nfmt.Println(evalᴛ1(ᴛ1, ᴛ2));",
		"var evalᴛ2 = pick();\nvar (ᴛ3, ᴛ4) = g();\nnint r = evalᴛ2(ᴛ3, ᴛ4);",
		// A receiver that is a call.
		"var evalᴛ3 = mk();\nvar (ᴛ5, ᴛ6) = g();\nfmt.Println(r, evalᴛ3.scaled(ᴛ5, ᴛ6));",
		// A parenthesized callee: hoisted whole, so the call is not read as a cast.
		"var evalᴛ4 = pick();\nvar (ᴛ7, ᴛ8) = g();\nfmt.Println(evalᴛ4(ᴛ7, ᴛ8));",
		// A go or defer statement whose own call is the spread: the callee is evaluated at the statement, ahead of g().
		"var evalᴛ1 = pickV();\ndefer(ᴛ1 => evalᴛ1(ᴛ1.Item1, ᴛ1.Item2), g(), ref ᒐ);",
		"var evalᴛ1 = pickV();\ngoǃ(ᴛ1 => evalᴛ1(ᴛ1.Item1, ᴛ1.Item2), g());",
		// Controls: a function name, a func variable and a plain receiver read nothing before the calls.
		"var (ᴛ9, ᴛ10) = g();\nfmt.Println(add(ᴛ9, ᴛ10));",
		// h is a name, never a callee hoist; but h(g()) runs before the second spread, so the call moves whole.
		"var (ᴛ11, ᴛ12) = g();\nvar evalᴛ5 = h(ᴛ11, ᴛ12);\nvar (ᴛ13, ᴛ14) = g();\nfmt.Println(evalᴛ5, p.scaled(ᴛ13, ᴛ14));",
		// A package-level initializer: the callee or receiver is a hidden static field ahead of the tuple field, since
		// static field initializers run in textual order.
		"internal static Func<nint, nint, nint> evalᴛ1ʗ = pick();\ninternal static (nint, nint) tupleᴛ1ʗ = g();\ninternal static nint pv = evalᴛ1ʗ(tupleᴛ1ʗ.Item1, tupleᴛ1ʗ.Item2);",
		"internal static point evalᴛ2ʗ = mk();\ninternal static (nint, nint) tupleᴛ2ʗ = g();\ninternal static nint pr = evalᴛ2ʗ.scaled(tupleᴛ2ʗ.Item1, tupleᴛ2ʗ.Item2);",
		// A relocated package var: its init method hoists the callee as a statement ahead of the spread's.
		"var evalᴛ6 = pick();\nvar (ᴛ15, ᴛ16) = gl();\npm = evalᴛ6(ᴛ15, ᴛ16);",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want\n%s\nin:\n%s", want, cs)
		}
	}

	// Four callee hoists in main and h(g()) ahead of the second spread, one each in the go and defer functions, one in
	// pm's init method, and two hidden fields: none for a control.
	if hoists := len(regexp.MustCompile(`(var evalᴛ\d+|evalᴛ\d+ʗ) = `).FindAllString(cs, -1)); hoists != 10 {
		t.Errorf("want 10 hoists, got %d (a control was hoisted, or a shape was missed):\n%s", hoists, cs)
	}
}

const shortCircuitSpreadFixture = `package main

import "fmt"

func g() (int, int) {
	fmt.Println("g")
	return 1, 2
}

func f(a, b int) bool { return a+b == 3 }

func pick() func(int, int) bool {
	fmt.Println("pick")
	return f
}

type q struct{}

func (q) same(a, b int) bool { return a == b }

func mk() q {
	fmt.Println("mk")
	return q{}
}

func cond(ok bool) bool {
	if ok && f(g()) {
		return true
	}

	x := ok || pick()(g())

	for ok && mk().same(g()) {
		ok = false
	}

	switch {
	case pick()(g()):
		x = false
	}

	return f(g()) && x
}

func main() { fmt.Println(cond(true)) }

var pk = true && pick()(g())
`

// A spread in the right operand of && or ||, or in a switch case, runs only when Go reaches it, so neither its argument
// call nor its callee may move ahead of the statement: the operand sequences them itself with always-matching var
// patterns (convShortCircuitOperand). A spread in a left operand runs either way and keeps the statement's prelude.
func TestShortCircuitSpreadStaysInsideItsOperand(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, shortCircuitSpreadFixture)

	for _, want := range []string{
		"if (ok && (g() is var (ᴛ1, ᴛ2) && f(ᴛ1, ᴛ2))) {",
		"var x = ok || ((pick()) is var evalᴛ1 && g() is var (ᴛ3, ᴛ4) && evalᴛ1(ᴛ3, ᴛ4));",
		// A loop condition whose only spread is in a right operand keeps its header: nothing spilled.
		"while (ok && ((mk()) is var evalᴛ2 && g() is var (ᴛ5, ᴛ6) && evalᴛ2.same(ᴛ5, ᴛ6))) {",
		"case {} when ((pick()) is var evalᴛ3 && g() is var (ᴛ7, ᴛ8) && evalᴛ3(ᴛ7, ᴛ8)):",
		// The left operand runs either way: the statement's prelude, as before.
		"var (ᴛ9, ᴛ10) = g();\nreturn f(ᴛ9, ᴛ10) && x;",
		"internal static bool pk = true && ((pick()) is var evalᴛ1 && g() is var (ᴛ11, ᴛ12) && evalᴛ1(ᴛ11, ᴛ12));",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want\n%s\nin:\n%s", want, cs)
		}
	}

	// Nothing of a right operand or a case reaches a prelude: the only statement-level spread is the left operand's.
	if spills := len(regexp.MustCompile(`var \(ᴛ\d+, ᴛ\d+\) = `).FindAllString(cs, -1)); spills != 1 {
		t.Errorf("want 1 prelude spread (the left operand's), got %d:\n%s", spills, cs)
	}

	if hoists := len(regexp.MustCompile(`var evalᴛ\d+ = `).FindAllString(cs, -1)); hoists != 0 {
		t.Errorf("want no callee hoisted to a prelude, got %d:\n%s", hoists, cs)
	}
}

// spreadLeftCallsFixture holds a call written to the LEFT of a spread in each place a spread's results spill: a
// statement, a return, an && operand, a case, a package-level holder and a relocated var's init method; a call to the
// right of the spread, which stays where it is; and a read that already moves a call past the spread, whose hoists
// the spread joins.
const spreadLeftCallsFixture = `package main

import "fmt"

func g() (int, int) {
	fmt.Println("g")
	return 1, 2
}

func f(a, b int) int { return a + b }

func h() int {
	fmt.Println("h")
	return 3
}

func k(a, b int) int { return a + b }

func idx() int { return 0 }

var pv = h() == f(g())
var pr = later + h() + f(g())
var later = 1

func ret() int { return h() + f(g()) }

func main() {
	x := h() == f(g())
	ok := x
	y := ok && h() == f(g())
	switch {
	case h() == f(g()):
		fmt.Println("case")
	}
	_ = k(f(g()), h())
	s := []int{1}
	_ = s[idx()] + f(g())
	fmt.Println(y, ret(), pv, pr)
}
`

func TestSpreadMovesTheCallsToItsLeftAheadOfIt(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, spreadLeftCallsFixture)

	for _, want := range []string{
		// A package-level holder: a hidden static field of its own ahead of the tuple field.
		"internal static nint evalᴛ1ʗ = h();\ninternal static (nint, nint) tupleᴛ1ʗ = g();\ninternal static bool pv = evalᴛ1ʗ == f(tupleᴛ1ʗ.Item1, tupleᴛ1ʗ.Item2);",
		// A relocated var's init method, a return and a statement: the prelude, h first, with no blank line between.
		"var evalᴛ1 = h();\nvar (ᴛ1, ᴛ2) = g();\npr = later + evalᴛ1 + f(ᴛ1, ᴛ2);",
		"var evalᴛ1 = h();\nvar (ᴛ3, ᴛ4) = g();\nreturn evalᴛ1 + f(ᴛ3, ᴛ4);",
		"var evalᴛ1 = h();\nvar (ᴛ5, ᴛ6) = g();\nvar x = evalᴛ1 == f(ᴛ5, ᴛ6);",
		// An && operand and a case: the sequencing prefix, h's pattern ahead of the spread's.
		"var y = ok && ((h()) is var evalᴛ2 && g() is var (ᴛ7, ᴛ8) && evalᴛ2 == f(ᴛ7, ᴛ8));",
		"case {} when ((h()) is var evalᴛ3 && g() is var (ᴛ9, ᴛ10) && evalᴛ3 == f(ᴛ9, ᴛ10)):",
		// A call to the right of the spread stays where it is.
		"var (ᴛ11, ᴛ12) = g();\n_ = k(f(ᴛ11, ᴛ12), h());",
		// A read that moves a call past the spread: the spread joins the read trigger's hoists, in Go's order.
		"var evalᴛ4 = idx();\nvar (ᴛ13, ᴛ14) = g();\nvar evalᴛ5 = f(ᴛ13, ᴛ14);\n_ = s[evalᴛ4] + evalᴛ5;",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want\n%s\nin:\n%s", want, cs)
		}
	}
}

// spreadPrefixPrecedenceFixture moves a unit that is itself a binary expression into an && operand's or a case's
// sequencing prefix. C#'s `is` binds tighter than ==, && and ||, so the unit must be parenthesized: unparenthesized,
// `p() && q() is var evalᴛ1` tests only q() and skips the spread and its call when p() is false.
const spreadPrefixPrecedenceFixture = `package main

import "fmt"

func g() (int, int) { return 1, 2 }

func fb(a, b int) bool { return a+b < 0 }

func f(a, b int) int { return a + b }

func p() bool { return false }

func q() bool { return true }

func cnt(xs []any) int { return len(xs) }

func main() {
	ok := true
	ba, bb := 1, 1
	u := ok && (p() && q()) == fb(g())
	switch {
	case (p() || q()) == fb(g()):
		fmt.Println("case")
	}
	c := ok && cnt([]any{ba == bb, f(g())}) > 0
	fmt.Println(u, c)
}
`

func TestSpreadPrefixParenthesizesTheMovedUnit(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, spreadPrefixPrecedenceFixture)

	for _, want := range []string{
		"var u = ok && ((p() && q()) is var evalᴛ1 && g() is var (ᴛ1, ᴛ2) && (evalᴛ1) == fb(ᴛ1, ᴛ2));",
		"case {} when ((p() || q()) is var evalᴛ2 && g() is var (ᴛ3, ᴛ4) && (evalᴛ2) == fb(ᴛ3, ᴛ4)):",
		"var c = ok && ((ba == bb) is var evalᴛ3 && g() is var (ᴛ5, ᴛ6) && cnt(slice<any>([evalᴛ3, f(ᴛ5, ᴛ6)])) > 0);",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want\n%s\nin:\n%s", want, cs)
		}
	}
}

// spreadInnerCallFixture spreads a method call whose receiver is itself a call. The receiver runs as part of the spread,
// ahead of its results in either form, so it is not to the left of the spread and nothing moves it: only h(), which is.
const spreadInnerCallFixture = `package main

import "fmt"

type T struct{ n int }

func mk(n int) T { return T{n} }

func (t T) pair() (int, int) { return t.n, 1 }

func f(a, b int) int { return a + b }

func h() int { return 3 }

var pp = f(mk(2).pair())

func main() {
	x := h() + f(mk(5).pair())
	fmt.Println(x, pp)
}
`

func TestSpreadKeepsACallInsideTheSpread(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, spreadInnerCallFixture)

	for _, want := range []string{
		"internal static (nint, nint) tupleᴛ1ʗ = mk(2).pair();",
		"var evalᴛ1 = h();\nvar (ᴛ1, ᴛ2) = mk(5).pair();\nnint x = evalᴛ1 + f(ᴛ1, ᴛ2);",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want\n%s\nin:\n%s", want, cs)
		}
	}

	for _, unwanted := range []string{"= mk(2);", "= mk(5);"} {
		if strings.Contains(cs, unwanted) {
			t.Errorf("a call inside the spread moved: %q in:\n%s", unwanted, cs)
		}
	}
}

// spreadLeftOperandFixture holds a spread in the LEFT operand of an && or || and in a map literal: units the walk keeps
// closed, which the spread opens because it runs whenever they do. What precedes it moves; the right operand of an &&
// or || stays a conditional unit, and a spread with nothing before it keeps its plain form.
const spreadLeftOperandFixture = `package main

import "fmt"

func g() (int, int)     { return 1, 2 }
func f(a, b int) int    { return a + b }
func fb(a, b int) bool  { return a+b > 0 }
func h() int            { return 3 }
func k() int            { return 4 }
func ok() bool          { return true }
func b2i(b bool) int    { if b { return 1 }; return 0 }

func r1(p bool) bool { return h() == f(g()) && p }

func main() {
	p, q := true, false
	x := p && (h() == f(g()) || q)
	y := k() + b2i(fb(g()) && ok())
	m := map[int]int{h(): f(g())}
	z := fb(g()) && ok()
	fmt.Println(r1(true), x, y, m, z)
}
`

func TestSpreadOpensALeftOperandAndAMapLiteral(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, spreadLeftOperandFixture)

	for _, want := range []string{
		"var evalᴛ1 = h();\nvar (ᴛ1, ᴛ2) = g();\nreturn evalᴛ1 == f(ᴛ1, ᴛ2) && p;",
		"var x = p && ((h()) is var evalᴛ1 && g() is var (ᴛ3, ᴛ4) && (evalᴛ1 == f(ᴛ3, ᴛ4) || q));",
		"var evalᴛ2 = k();\nvar (ᴛ5, ᴛ6) = g();\nnint y = evalᴛ2 + b2i(fb(ᴛ5, ᴛ6) && ok());",
		"var evalᴛ3 = h();\nvar (ᴛ7, ᴛ8) = g();\nvar m = new map<nint, nint>{[evalᴛ3] = f(ᴛ7, ᴛ8)};",
		"var (ᴛ9, ᴛ10) = g();\nvar z = fb(ᴛ9, ᴛ10) && ok();",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want\n%s\nin:\n%s", want, cs)
		}
	}
}

// spreadTwiceFixture has statements with two spreads, and one with a spread in a map literal beside an operand that a call
// writes. The operand that holds the first spread moves ahead of the second whole, and rendered as a temp it wrote its
// spread's results ahead of itself, so a call it holds to the left of them ran after them: Go runs h, g, f, and g ran first.
// The row SpreadCalleeOrder (spreadtwice.go) has the forms beside go run.
const spreadTwiceFixture = `package main

import "fmt"

var total int

func g() (int, int)  { return 1, 2 }
func g2() (int, int) { return 3, 4 }
func f(a, b int) int { return a + b }
func h() int         { total++; return 3 }
func k(a, b int) int { return a + b }
func ok() bool       { return true }

func and() (bool, int)  { return h() == f(g()) && ok(), f(g2()) }
func call() (int, int)  { return k(h(), f(g())), f(g2()) }
func nested() int       { return f(g3(k(h(), f(g())))) }
func g3(n int) (int, int) { return n, n }

func literal() (int, int) {
	v, w := map[int]int{h(): 1, 2: f(g())}[2]+total, ok2()
	return v, w
}
func ok2() int { return 1 }

func main() { fmt.Println(and()); fmt.Println(call()); fmt.Println(nested()); fmt.Println(literal()) }
`

func TestSpreadBeforeALaterSpreadKeepsWhatIsLeftOfIt(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := strings.ReplaceAll(convertSpreadCalleeOrderFixture(t, spreadTwiceFixture), "\n\n", "\n")

	for _, want := range []string{
		// The && runs as one unit, its right operand too, with h ahead of g.
		"var evalᴛ1 = h();\nvar (ᴛ1, ᴛ2) = g();\nvar evalᴛ2 = evalᴛ1 == f(ᴛ1, ᴛ2) && ok();\nvar (ᴛ3, ᴛ4) = g2();\nreturn (evalᴛ2, f(ᴛ3, ᴛ4));",
		"var evalᴛ1 = h();\nvar (ᴛ5, ᴛ6) = g();\nvar evalᴛ2 = k(evalᴛ1, f(ᴛ5, ᴛ6));\nvar (ᴛ7, ᴛ8) = g2();\nreturn (evalᴛ2, f(ᴛ7, ᴛ8));",
		// A spread whose own argument holds one.
		"var evalᴛ1 = h();\nvar (ᴛ9, ᴛ10) = g();\nvar (ᴛ11, ᴛ12) = g3(k(evalᴛ1, f(ᴛ9, ᴛ10)));",
		// The read of total keeps the map literal one unit, h ahead of g inside it.
		"var evalᴛ1 = h();\nvar (ᴛ13, ᴛ14) = g();\nvar evalᴛ2 = new map<nint, nint>{[evalᴛ1] = 1, [2] = f(ᴛ13, ᴛ14)};",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want\n%s\nin:\n%s", want, cs)
		}
	}
}

// spreadThunkOperandsFixture defers and spawns calls whose own argument is a multi-value spread. The thunk receives
// the spread's tuple; Go evaluates the function value and the receiver at the statement, so a receiver or func value
// the thunk would read when it runs (a package-level variable, an element, a field) is snapshotted as `ᴛ0`. A local
// variable is copied by the capture hoist already and keeps its form. gc reads such an operand after g, which can write it, so
// g's tuple is a temp ahead of the statement.
const spreadThunkOperandsFixture = `package main

type T struct{ n int }

func (t T) m(a, b int)   {}
func (t *T) pm(a, b int) {}

type H struct{ fn func(int, int) }

func g() (int, int) { return 1, 2 }

var gv = T{1}
var gp = &T{1}
var gf = func(a, b int) {}

func main() {
	defer gv.m(g())
	defer gp.pm(g())
	defer gf(g())
	fns := []func(int, int){gf}
	j := 0
	defer fns[j](g())
	h := &H{fn: gf}
	defer h.fn(g())
	lv := T{1}
	defer lv.m(g())
	go gv.m(g())
	gv, gp, gf, j, lv = T{9}, &T{9}, nil, 1, T{9}
}
`

func TestSpreadThunkSnapshotsItsReceiverAndFuncValue(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, spreadThunkOperandsFixture)

	for _, want := range []string{
		"defer((ᴛ0, ᴛ1) => ᴛ0.m(ᴛ1.Item1, ᴛ1.Item2), gv, evalᴛ1, ref ᒐ);",
		"defer((ᴛ0, ᴛ1) => ᴛ0.pm(ᴛ1.Item1, ᴛ1.Item2), gp, evalᴛ2, ref ᒐ);",
		"defer((ᴛ0, ᴛ1) => ᴛ0(ᴛ1.Item1, ᴛ1.Item2), gf, evalᴛ3, ref ᒐ);",
		"defer((ᴛ0, ᴛ1) => ᴛ0(ᴛ1.Item1, ᴛ1.Item2), fnsʗ1[j], evalᴛ4, ref ᒐ);",
		"defer((ᴛ0, ᴛ1) => ᴛ0(ᴛ1.Item1, ᴛ1.Item2), hʗ1.fn, evalᴛ5, ref ᒐ);",
		"defer(ᴛ1 => lvʗ1.m(ᴛ1.Item1, ᴛ1.Item2), g(), ref ᒐ);",
		"goǃ((ᴛ0, ᴛ1) => ᴛ0.m(ᴛ1.Item1, ᴛ1.Item2), gv, evalᴛ6);",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want\n%s\nin:\n%s", want, cs)
		}
	}
}

// spreadDeferArgumentFixture nests a spread inside a go or defer argument. Go evaluates the arguments at the statement,
// so the spread's results spill into the statement's prelude with the operand hoists, and the eager argument reads the
// tuple temps; passed whole, `f(g())` gave f one argument where it takes two (CS7036).
const spreadDeferArgumentFixture = `package main

func g() (int, int)      { return 1, 2 }
func f(a, b int) int     { return a + b }
func h() int             { return 3 }
func k() int             { return 4 }
func p() bool            { return true }
func use(b bool, n int)  {}

func main() {
	defer func(b bool) {}(h() == f(g()))
	defer use(h() == f(g()), k())
	go func(b bool) {}(h() == f(g()) && p())
}
`

func TestSpreadInADeferArgumentSpillsAtTheStatement(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, spreadDeferArgumentFixture)

	for _, want := range []string{
		"var evalᴛ1 = h();\nvar (ᴛ1, ᴛ2) = g();\ndefer(",
		"}, evalᴛ1 == f(ᴛ1, ᴛ2), ref ᒐ);",
		"var evalᴛ2 = h();\nvar (ᴛ3, ᴛ4) = g();\ndefer(use, evalᴛ2 == f(ᴛ3, ᴛ4), k(), ref ᒐ);",
		"}, evalᴛ3 == f(ᴛ5, ᴛ6) && p());",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want\n%s\nin:\n%s", want, cs)
		}
	}
}

// spreadReadTriggerFixture holds a read the operand order already orders (`s[idx()]`, an element a later call can
// write) beside a spread. The read trigger hoists every call up to the last one after the read, and the spread with
// them: rendering its holder's hoist spills the spread's results just ahead of it, so idx, g and f keep Go's order.
const spreadReadTriggerFixture = `package main

import "fmt"

var s = []int{10, 20}

func g() (int, int)  { s[0] = 5; return 1, 2 }
func f(a, b int) int { return a + b }
func idx() int       { return 0 }
func k(a int) int    { return a }

func main() {
	x := s[idx()] + f(g())
	y := k(s[idx()]) + s[0] + f(g())
	fmt.Println(x, y)
}
`

func TestSpreadJoinsTheReadTriggersHoists(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, spreadReadTriggerFixture)

	for _, want := range []string{
		"var evalᴛ1 = idx();\nvar (ᴛ1, ᴛ2) = g();\nvar evalᴛ2 = f(ᴛ1, ᴛ2);\nnint x = s[evalᴛ1] + evalᴛ2;",
		"var evalᴛ3 = idx();\nvar evalᴛ4 = k(s[evalᴛ3]);\nvar (ᴛ3, ᴛ4) = g();\nvar evalᴛ5 = f(ᴛ3, ᴛ4);\nnint y = evalᴛ4 + s[0] + evalᴛ5;",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want\n%s\nin:\n%s", want, cs)
		}
	}
}

const spreadCommaOkFixture = `package main

import "fmt"

func g() (int, int)  { return 1, 2 }
func f(a, b int) int { return a + b }
func idx() int       { return 0 }
func li() int        { return 0 }

func main() {
	m := map[int]int{3: 7}
	v, ok := m[idx()+f(g())]
	v, ok = m[idx()+f(g())]
	chs := []chan int{nil, nil, nil, make(chan int, 1)}
	chs[3] <- 9
	r, rok := <-chs[idx()+f(g())]
	ifs := []any{0, 0, 0, 5}
	n, nok := ifs[idx()+f(g())].(int)
	arr := []int{0}
	arr[li()], ok = m[f(g())]
	chs[3] <- 9
	select {
	case s := <-chs[idx()+f(g())]:
		fmt.Println(s)
	}
	fmt.Println(v, ok, r, rok, n, nok)
}
`

// A comma-ok form orders the calls of its operand as a single-value read does: idx runs before g. A select receive
// case's channel operand does too, through the operand order its prelude opens (visitSelectStmt.go).
func TestSpreadInACommaOkFormOrdersItsOperand(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, spreadCommaOkFixture)

	for _, want := range []string{
		"var evalᴛ1 = idx();\nvar (ᴛ1, ᴛ2) = g();\nvar (v, ok) = m[evalᴛ1 + f(ᴛ1, ᴛ2), ꟷ];",
		"var evalᴛ2 = idx();\nvar (ᴛ3, ᴛ4) = g();\n(v, ok) = m[evalᴛ2 + f(ᴛ3, ᴛ4), ꟷ];",
		"var evalᴛ3 = idx();\nvar (ᴛ5, ᴛ6) = g();\nvar (r, rok) = ᐸꟷ(chs[evalᴛ3 + f(ᴛ5, ᴛ6)], ꟷ);",
		"var evalᴛ4 = idx();\nvar (ᴛ7, ᴛ8) = g();\nvar (n, nok) = ifs[evalᴛ4 + f(ᴛ7, ᴛ8)]._<nint>(ᐧ);",
		// An assignment's left side runs its calls first.
		"var evalᴛ5 = li();\nvar (ᴛ9, ᴛ10) = g();\n(arr[evalᴛ5], ok) = m[f(ᴛ9, ᴛ10), ꟷ];",
		// A select receive case's channel operand.
		"var evalᴛ6 = idx();\nvar (ᴛ11, ᴛ12) = g();\nvar selᴛ1 = chs[evalᴛ6 + f(ᴛ11, ᴛ12)];",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want\n%s\nin:\n%s", want, cs)
		}
	}
}

// spreadSwitchTagFixture spreads a multi-value call in a switch tag. The tag renders after the switch's prelude has
// been written, and in more than one place, so the whole tag is evaluated once into a temp ahead of the switch, with the
// spread's results just before it: Go evaluates the tag once, before the cases.
const spreadSwitchTagFixture = `package main

import "fmt"

func g() (int, int)  { return 1, 2 }
func f(a, b int) int { return a + b }
func h() int         { return 3 }

func main() {
	switch f(g()) {
	case 3:
		fmt.Println("three")
	}
	switch h() == f(g()) {
	case true:
		fmt.Println("equal")
	}
}
`

func TestSpreadInASwitchTagEvaluatesOnceAheadOfIt(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, spreadSwitchTagFixture)

	for _, want := range []string{
		"var (ᴛ1, ᴛ2) = g();\nvar evalᴛ1 = f(ᴛ1, ᴛ2);\nswitch (evalᴛ1) {",
		"var evalᴛ2 = h();\nvar (ᴛ3, ᴛ4) = g();\nvar evalᴛ3 = evalᴛ2 == f(ᴛ3, ᴛ4);\nswitch (evalᴛ3) {",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want\n%s\nin:\n%s", want, cs)
		}
	}
}

const spreadTypeSwitchFixture = `package main

import "fmt"

func g() (int, int)     { return 1, 2 }
func f(a, b int) int    { return a + b }
func h() int            { return 3 }
func wrap(a, b int) any { return a + b }

func main() {
	switch v := wrap(g()).(type) {
	case int:
		fmt.Println("int", v)
	case string, bool:
		fmt.Println("other", v)
	}
	switch wrap(g()).(type) {
	case int:
		fmt.Println("int")
	}
	switch {
	case f(g()) == 4:
		fmt.Println("four")
	case h()+f(g()) == 6:
		fmt.Println("six")
	}
}
`

// A spread in a type switch's guard is evaluated once ahead of the switch, as a tag is, and the re-binding arm reads
// the temp; a spread in a tagless label that compares with a constant keeps the sequenced `==` form, not the constant
// pattern, which would pass g's results to f as one argument. main's two type switches carry four case labels, so the
// spread temps start at ᴛ5 (tempNumbering.go).
func TestSpreadInATypeSwitchGuardAndATaglessPatternLabel(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, spreadTypeSwitchFixture)

	for _, want := range []string{
		"var (ᴛ5, ᴛ6) = g();\nvar evalᴛ1 = wrap(ᴛ5, ᴛ6);\nswitch (evalᴛ1.type()) {",
		"case bool _: {\nvar v = evalᴛ1;",
		"var (ᴛ7, ᴛ8) = g();\nvar evalᴛ2 = wrap(ᴛ7, ᴛ8);\nswitch (evalᴛ2.type()) {",
		"case {} when (g() is var (ᴛ9, ᴛ10) && f(ᴛ9, ᴛ10) == 4): {",
		"case {} when ((h()) is var evalᴛ3 && g() is var (ᴛ11, ᴛ12) && evalᴛ3 + f(ᴛ11, ᴛ12) == 6): {",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want\n%s\nin:\n%s", want, cs)
		}
	}
}

// varCommaOkFixture declares two names from one comma-ok value with `var`, beside the same statement with `:=`. The
// declaration takes the hoists of its operand as the `:=` form does (visitValueSpec): a spread in it is spilled, where it
// was passed whole (CS7036), and a method value in it copies its receiver, where it saw a later write (silent: Go prints
// 0, the C# printed 1).
const varCommaOkFixture = `package main

import "fmt"

func g() (int, int)  { return 1, 2 }
func f(a, b int) int { return a + b }

type C struct{ n int }

func (c C) Get() int { return c.n }
func (c *C) Inc()    { c.n++ }

func main() {
	m := map[int]string{3: "x"}
	var y, ok = m[f(g())]
	y2, ok2 := m[f(g())]
	fmt.Println(y, ok, y2, ok2)
	c := C{}
	var f1, ok1 = any(c.Get).(func() int)
	f2, ok3 := any(c.Get).(func() int)
	c.Inc()
	fmt.Println(f1(), ok1, f2(), ok3)
}
`

func TestVarCommaOkDeclarationSpillsASpread(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, varCommaOkFixture)

	for _, want := range []string{
		"var (ᴛ1, ᴛ2) = g();\nvar (y, ok) = m[f(ᴛ1, ᴛ2), ꟷ];",
		"var (ᴛ3, ᴛ4) = g();\nvar (y2, ok2) = m[f(ᴛ3, ᴛ4), ꟷ];",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want\n%s\nin:\n%s", want, cs)
		}
	}
}

func TestVarCommaOkDeclarationCopiesAMethodValuesReceiver(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, varCommaOkFixture)

	for _, want := range []string{
		"var cʗ1 = c;\nvar (f1, ok1) = ((any)([GoWrapper(\"C.Get-fm\")] () => cʗ1.Get()))._ᶠ<Func<nint>>(ᐧ);",
		"var cʗ2 = c;\nvar (f2, ok3) = ((any)([GoWrapper(\"C.Get-fm\")] () => cʗ2.Get()))._ᶠ<Func<nint>>(ᐧ);",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want\n%s\nin:\n%s", want, cs)
		}
	}
}

// A func value whose callee runs a call is read at its place, ahead of the arguments, and one that runs none stays where
// Go wrote it, though gc reads it after them: KnownIssues.md "A func variable called with arguments that replace it".
func TestAFuncVariableStaysAheadOfItsArguments(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, `package main

import "fmt"

type holder struct{ f func(int) }

func (h *holder) reset() int {
	h.f = func(a int) { fmt.Println("new", a) }
	return 1
}

func two() (int, int) { return 1, 2 }

func runs() []func(int, int) { return []func(int, int){func(a, b int) { fmt.Println(a, b) }} }

func main() {
	h := &holder{}
	h.reset()
	h.f(h.reset())
	runs()[0](two())
}
`)

	for _, want := range []string{
		"\nh.reset();\nh.f(h.reset());\n",
		"\nvar evalᴛ1 = runs()[0];\nvar (ᴛ1, ᴛ2) = two();\nevalᴛ1(ᴛ1, ᴛ2);\n",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("missing %q in:\n%s", want, cs)
		}
	}
}

// A deferred or spawned method call's receiver is the statement's own operand, not a method value: the calls in it run ahead of
// a spread among the arguments, and a receiver that a call can write is read after the call's own spread. So does the key of a
// map store: `m[string(b)]` is read in place for a lookup alone. The row SpreadCalleeOrder (deferreceiver.go) has the output.
func TestDeferredReceiverRunsAheadOfASpreadInTheArguments(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, `package main

type box struct{ n int }

func mk(n int) box          { return box{n} }
func pair() (int, int)      { return 1, 2 }
func sum(a, b int) int      { return a + b }
func key() []byte           { return []byte("k") }
func (b box) show(n int)    {}
func (b box) two(x, y int)  {}

var shared box

func main() {
	defer mk(1).show(sum(pair()))
	go box{sum(3, 4)}.show(sum(pair()))
	defer shared.two(pair())
	m := map[string]int{}
	m[string(key())] = sum(pair())
}
`)

	for _, want := range []string{
		"var evalᴛ1 = mk(1);\nvar (ᴛ1, ᴛ2) = pair();\ndefer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), evalᴛ1, sum(ᴛ1, ᴛ2), ref ᒐ);",
		"var evalᴛ2 = sum(3, 4);\nvar (ᴛ3, ᴛ4) = pair();\ngoǃ((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), new box(evalᴛ2), sum(ᴛ3, ᴛ4));",
		"var evalᴛ3 = pair();\ndefer((ᴛ0, ᴛ1) => ᴛ0.two(ᴛ1.Item1, ᴛ1.Item2), shared, evalᴛ3, ref ᒐ);",
		"var evalᴛ4 = key();\nvar (ᴛ5, ᴛ6) = pair();\nvar evalᴛ5 = sum(ᴛ5, ᴛ6);\nm[((@string)evalᴛ4)] = evalᴛ5;",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("missing %q in:\n%s", want, cs)
		}
	}
}
