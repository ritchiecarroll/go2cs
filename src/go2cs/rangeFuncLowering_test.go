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
//     of its frame when it defers, and the frame's catch arm returns them.
package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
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

	if !strings.Contains(framed, "GoFrame.Capture("+GoFrameVar+"p); return "+result+"; }") {
		t.Errorf("framed: expected the catch arm to return %s:\n%s", result, framed)
	}
}
