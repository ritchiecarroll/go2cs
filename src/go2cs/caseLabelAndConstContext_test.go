// caseLabelAndConstContext_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards a second set of places where a Go constant, or a case label, lost its Go meaning in the emitted C#:
//
//  1. A case label is the right operand of `ᴛ == label`. A label that binds as loosely as `==`, or more
//     loosely, was read by C# as `(ᴛ == a) && b`: `switch v { case a && b: }` missed where Go hits. Such a
//     label is parenthesized (caseLabelAsEqualityOperand); a comparison label failed to compile (CS0019).
//  2. A label C# does not accept as a constant (`case uint64(math.MaxUint64) - 1`, `case ^int(0)`, CS0150) is
//     compared with `==` in a `when` clause (compoundLabelHasNoCSharpConstant).
//  3. A sign over a parenthesized sign, `-(-5)`, reached an inferred type parameter as a C# int.
//  4. A float literal that holds an integer is an integer constant in an integer context: `var t uint64 =
//     123456789.0 * 1000` was int32 arithmetic (CS0220).
//  5. `^` takes an integer operand whatever the context: `var t float32 = ^0` emitted `~0F` (CS0023).
//  6. A defined narrow unsigned type with a step past uint32, `var t Kind = (1 << 40) >> 38`, folds (CS0019).
//  7. A constant of a defined type over uint or uintptr whose value is past uint32 is spelled `UL` (CS0030).
//  8. A concatenation of string literals handed to a type parameter is an @string, as a single literal is
//     (CS0411), and converts to a defined string type through @string.
//
// Each positive has a control beside it that must keep the Go text.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func convertCaseLabelFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/caselabel\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import (
	"fmt"
	"math"
)

type Name string
type Kind uint8
type Word uint
type Addr uintptr

const word Word = 3
const addr Addr = 3

const product = word * 5000000000
const addrProduct = addr * 5000000000
const smallProduct = word * 5

func same[T comparable](a, b T) bool { return a == b }

func viaGen[T any](v T) string { return fmt.Sprintf("%T", v) }

func boolLabels(v, a, b bool, x, y int) string {
	switch v {
	case a && b:
		return "and"
	case a || b:
		return "or"
	case x == y:
		return "eq"
	case x < y:
		return "lt"
	case !a:
		return "not"
	}

	return "none"
}

func constLabels(v bool) string {
	switch v {
	case true && false:
		return "f"
	case 1 == 1.0:
		return "t"
	}

	return "none"
}

func wideLabels(v uint64, n int) string {
	switch v {
	case uint64(math.MaxUint64) - 1:
		return "top-1"
	case 0:
		return "zero"
	}

	switch n {
	case ^int(0):
		return "ones"
	}

	return "none"
}

func plainLabels(n int) string {
	switch n {
	case 1 << 4:
		return "16"
	case 3 + 4:
		return "7"
	}

	return "none"
}

func signs() {
	fmt.Println(viaGen(-(-5)), viaGen(+(-5)), viaGen(-5), viaGen(-(-5.5)))
}

func floatLiterals() {
	var a uint64 = 123456789.0 * 1000
	var b uint64 = 3.0 + 4
	var c float64 = 123456789.0 * 1000
	fmt.Println(a, b, c)
}

func complement() {
	var a float32 = ^0
	var b float64 = ^5 + 1
	var c int = ^0
	fmt.Println(a, b, c)
}

func narrowSteps() {
	var a Kind = (1 << 40) >> 38
	var b Kind = (1 << 4) >> 2
	fmt.Println(a, b)
}

func concat(v string, n Name) {
	fmt.Println(same(v, "a"+"b"), same(n, "a"+"b"), same(v, "ab"), same(v, "a"+v))
}

func main() {
	fmt.Println(boolLabels(false, true, false, 1, 2), constLabels(false), wideLabels(0, -1), plainLabels(16))
	fmt.Println(product, addrProduct, smallProduct)
	signs()
	floatLiterals()
	complement()
	narrowSteps()
	concat("ab", "ab")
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

	return readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "caselabel", "main.cs"))
}

// TestCaseLabelIsParenthesizedAsAnEqualityOperand requires parentheses around a label that binds as loosely
// as `==`, and none around one that binds tighter.
func TestCaseLabelIsParenthesizedAsAnEqualityOperand(t *testing.T) {
	isolateConverterPathGlobals(t)

	cs := convertCaseLabelFixture(t)
	labels := funcBody(t, cs, "boolLabels(")

	for _, want := range []string{"ᴛ == (a && b)", "ᴛ == (a || b)", "ᴛ == (x == y)"} {
		if !strings.Contains(labels, want) {
			t.Errorf("C# reads the label as part of the comparison, want %q:\n%s", want, labels)
		}
	}

	consts := funcBody(t, cs, "constLabels(")

	for _, want := range []string{"ᴛ == (true && false)", "ᴛ == (1 == 1.0D)"} {
		if !strings.Contains(consts, want) {
			t.Errorf("a constant label is read as part of the comparison, want %q:\n%s", want, consts)
		}
	}

	// CONTROLS: a relational or unary label binds tighter than `==` and keeps the Go text.
	for _, want := range []string{"ᴛ == x < y", "ᴛ == !a"} {
		if !strings.Contains(labels, want) {
			t.Errorf("a label that binds tighter than == was changed, want %q:\n%s", want, labels)
		}
	}
}

// TestCaseLabelWithoutACSharpConstantIsCompared requires the `when` form with a cast for a label C# refuses as a
// constant pattern, and leaves the text of a label over literals as it was.
func TestCaseLabelWithoutACSharpConstantIsCompared(t *testing.T) {
	isolateConverterPathGlobals(t)

	cs := convertCaseLabelFixture(t)
	wide := funcBody(t, cs, "wideLabels(")

	for _, want := range []string{"MaxUint64 - 1:", "when ᴛ == ~(nint)0:"} {
		if !strings.Contains(wide, want) || strings.Count(wide, "case var ᴛ when") != 2 {
			t.Errorf("a label C# has no constant for is not compared, want %q in two when clauses:\n%s", want, wide)
		}
	}

	// CONTROLS: constants C# accepts stay constant patterns.
	if !strings.Contains(wide, "case 0:") {
		t.Errorf("a literal label beside a compared one was changed:\n%s", wide)
	}

	// A complement or a sign over literals is a C# constant: the label keeps its text and takes no cast.
	plain := funcBody(t, cs, "plainLabels(")

	for _, want := range []string{"ᴛ == ~0:", "ᴛ == ~5:", "ᴛ == (1 << 4):", "ᴛ == -(7):"} {
		if !strings.Contains(plain, want) {
			t.Errorf("a label over literals was changed, want %q:\n%s", want, plain)
		}
	}
}

// TestSignOverSignReachesATypeParameterAsInt requires Go's int for an untyped constant under a sign over a
// parenthesized sign, and leaves a float constant alone.
func TestSignOverSignReachesATypeParameterAsInt(t *testing.T) {
	isolateConverterPathGlobals(t)

	signs := funcBody(t, convertCaseLabelFixture(t), "signs(")

	for _, want := range []string{"viaGen<nint>(-(-5))", "viaGen<nint>(+(-5))", "viaGen<nint>(-5)"} {
		if !strings.Contains(signs, want) {
			t.Errorf("the type parameter is inferred as a C# int, want %q:\n%s", want, signs)
		}
	}

	if !strings.Contains(signs, "viaGen(-(-5.5D))") {
		t.Errorf("a float constant was changed:\n%s", signs)
	}
}

// TestConstantTakesTheIntegerItsContextNeeds covers the three declarations C# refused: an integral float
// literal in an unsigned context, `^` in a float context, and a wide step in a defined narrow type.
func TestConstantTakesTheIntegerItsContextNeeds(t *testing.T) {
	isolateConverterPathGlobals(t)

	cs := convertCaseLabelFixture(t)
	floats := funcBody(t, cs, "floatLiterals(")

	for _, want := range []string{"uint64 a = 123456789000UL;", "uint64 b = 3 + 4;", "float64 c = 123456789.0D * 1000D;"} {
		if !strings.Contains(floats, want) {
			t.Errorf("an integral float literal, want %q:\n%s", want, floats)
		}
	}

	complement := funcBody(t, cs, "complement(")

	for _, want := range []string{"float32 a = ~0;", "float64 b = ~5 + 1D;", "nint c = ~0;"} {
		if !strings.Contains(complement, want) {
			t.Errorf("a complement in a float context, want %q:\n%s", want, complement)
		}
	}

	if strings.Contains(complement, "~0F") || strings.Contains(complement, "~5D") {
		t.Errorf("a complement was given a float operand:\n%s", complement)
	}

	steps := funcBody(t, cs, "narrowSteps(")

	for _, want := range []string{"Kind a = (Kind)(4UL);", "Kind b = ((1 << 4) >> 2);"} {
		if !strings.Contains(steps, want) {
			t.Errorf("a defined narrow type, want %q:\n%s", want, steps)
		}
	}
}

// TestDefinedUintConstantPastUint32IsUnsigned requires the `UL` spelling for a folded constant of a defined
// type over uint or uintptr that C# would type `long`, and nowhere else.
func TestDefinedUintConstantPastUint32IsUnsigned(t *testing.T) {
	isolateConverterPathGlobals(t)

	cs := convertCaseLabelFixture(t)

	for _, want := range []string{
		"unchecked((Word)15000000000UL)",
		"unchecked((Addr)15000000000UL)",
		"smallProduct => /* word * 5 */ 15;",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("a constant of a defined unsigned type, want %q:\n%s", want, cs)
		}
	}
}

// TestStringLiteralConcatReachesATypeParameterAsGoString requires the @string cast on a concatenation of
// literals in a type-parameter slot, the further cast to a defined string type, and no change to a
// concatenation that already holds an @string operand.
func TestStringLiteralConcatReachesATypeParameterAsGoString(t *testing.T) {
	isolateConverterPathGlobals(t)

	concat := funcBody(t, convertCaseLabelFixture(t), "concat(")

	for _, want := range []string{
		`same(v, (@string)("a" + "b"))`,
		`same(n, (Name)((@string)("a" + "b")))`,
		`same(v, (@string)"ab")`,
		`same(v, "a" + v)`,
	} {
		if !strings.Contains(concat, want) {
			t.Errorf("a string constant in a type-parameter slot, want %q:\n%s", want, concat)
		}
	}
}
