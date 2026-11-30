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

	return strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "calleeorder", "main.cs")), "\r\n", "\n")
}

func TestSpreadEvaluatesACalleeOrReceiverThatCallsFirst(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	cs := convertSpreadCalleeOrderFixture(t, spreadCalleeOrderFixture)

	for _, want := range []string{
		// A callee that is a call: its value is hoisted before g()'s results, in an expression and a declaration.
		"var evalᴛ1 = pick();\n    var (ᴛ1, ᴛ2) = g();\n    fmt.Println(evalᴛ1(ᴛ1, ᴛ2));",
		"var evalᴛ2 = pick();\n    var (ᴛ3, ᴛ4) = g();\n    nint r = evalᴛ2(ᴛ3, ᴛ4);",
		// A receiver that is a call.
		"var evalᴛ3 = mk();\n    var (ᴛ5, ᴛ6) = g();\n    fmt.Println(r, evalᴛ3.scaled(ᴛ5, ᴛ6));",
		// A parenthesized callee: hoisted whole, so the call is not read as a cast.
		"var evalᴛ4 = pick();\n    var (ᴛ7, ᴛ8) = g();\n    fmt.Println(evalᴛ4(ᴛ7, ᴛ8));",
		// A go or defer statement whose own call is the spread: the callee is evaluated at the statement, ahead of g().
		"var evalᴛ1 = pickV();\n        defer(ᴛ1 => evalᴛ1(ᴛ1.Item1, ᴛ1.Item2), g(), ref ᒐ);",
		"var evalᴛ1 = pickV();\n    goǃ(ᴛ1 => evalᴛ1(ᴛ1.Item1, ᴛ1.Item2), g());",
		// Controls: a function name, a func variable and a plain receiver read nothing before the calls.
		"var (ᴛ9, ᴛ10) = g();\n    fmt.Println(add(ᴛ9, ᴛ10));",
		"fmt.Println(h(ᴛ11, ᴛ12), p.scaled(ᴛ13, ᴛ14));",
		// A package-level initializer: the callee or receiver is a hidden static field ahead of the tuple field, since
		// static field initializers run in textual order.
		"internal static Func<nint, nint, nint> evalᴛ1ʗ = pick();\ninternal static (nint, nint) tupleᴛ1ʗ = g();\ninternal static nint pv = evalᴛ1ʗ(tupleᴛ1ʗ.Item1, tupleᴛ1ʗ.Item2);",
		"internal static point evalᴛ2ʗ = mk();\ninternal static (nint, nint) tupleᴛ2ʗ = g();\ninternal static nint pr = evalᴛ2ʗ.scaled(tupleᴛ2ʗ.Item1, tupleᴛ2ʗ.Item2);",
		// A relocated package var: its init method hoists the callee as a statement ahead of the spread's.
		"var evalᴛ5 = pick();\n    var (ᴛ15, ᴛ16) = gl();\n    pm = evalᴛ5(ᴛ15, ᴛ16);",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want\n%s\nin:\n%s", want, cs)
		}
	}

	// Four hoists in main, one each in the go and defer functions, one in pm's init method, and two hidden fields:
	// none for a control.
	if hoists := len(regexp.MustCompile(`(var evalᴛ\d+|evalᴛ\d+ʗ) = `).FindAllString(cs, -1)); hoists != 9 {
		t.Errorf("want 9 callee hoists, got %d (a control was hoisted, or a shape was missed):\n%s", hoists, cs)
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
		"var x = ok || (pick() is var evalᴛ1 && g() is var (ᴛ3, ᴛ4) && evalᴛ1(ᴛ3, ᴛ4));",
		// A loop condition whose only spread is in a right operand keeps its header: nothing spilled.
		"while (ok && (mk() is var evalᴛ2 && g() is var (ᴛ5, ᴛ6) && evalᴛ2.same(ᴛ5, ᴛ6))) {",
		"case {} when (pick() is var evalᴛ3 && g() is var (ᴛ7, ᴛ8) && evalᴛ3(ᴛ7, ᴛ8)):",
		// The left operand runs either way: the statement's prelude, as before.
		"var (ᴛ9, ᴛ10) = g();\n    return f(ᴛ9, ᴛ10) && x;",
		"internal static bool pk = true && (pick() is var evalᴛ1 && g() is var (ᴛ11, ᴛ12) && evalᴛ1(ᴛ11, ᴛ12));",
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
