// constExprTypeAndValue_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the places a constant expression's Go type or value did not reach the emitted C#:
//
//  1. A constant of a narrow integer type (int8/uint8/int16/uint16) is an `int` constant in C#. A typed
//     destination converts it implicitly, but an interface boxes the `int` and a type parameter is inferred
//     from it: `any(uint8(3) + 1)` held an int32. Such a slot casts the expression
//     (narrowConstantReachesTypeSlot). A named string constant beside a literal had the same loss through a
//     plain C# string operand (constConcatHasNamedStringOperand).
//  2. An untyped step past int64 has no C# rendering, so `(1 << 100) >> 98` shifted an int32 by a masked
//     count and printed 0. The whole constant folds to Go's value (overflowingConstLiteral's signed arm,
//     floatContextConstLiteral, the unary root in convUnaryExpr).
//  3. Literal arithmetic that C# refuses to evaluate (CS0220, CS0266, CS0019) folds or respells its operand
//     (uintLiteralArithmeticOverflowsUint32, constExprOperandExceeds, floatLiteralShiftOperand). A cast of a
//     constant that leads with a sign is parenthesized (`(nint)(-8) & 0xff`), and the int64 minimum is a
//     signed literal where it is the operand of a larger constant.
//  4. A constant `>>` is exact in Go. C# cut a literal wider than the shift's type before shifting it, or
//     masked a count that reached the literal's own width (`300 >> 40` read `300 >> 8`). Such a shift takes
//     golib's guard at the operand's width (constShiftOperandOutsideType, constRshMaskedReceiver).
//  5. Builtin min and max are generic in golib, so a narrow constant argument is a type slot too.
//
// Each positive has a control beside it that must keep the Go text: the fold and the cast are for the sites
// C# gets wrong, and nowhere else.

package main

import (
	"go/build"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func convertConstExprFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module example.com/constexpr\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), `package main

import "fmt"

type Name string
type mode uint32

const bb byte = 200
const nm Name = "nm"
const u8 uint8 = 3
const i8 int8 = -3

type holder struct {
	v any
	w uint8
}

func gen[T any](v T) string { return fmt.Sprintf("%T", v) }

func show(v any) { fmt.Printf("%T %v\n", v, v) }

// POSITIVE -- an interface or a type parameter takes the constant with its Go type.
func typeSlots() any {
	show(any(uint8(3) + 1))
	fmt.Println(gen(uint16(1) + 1))
	show(u8 * 2)
	show(-i8)
	show(int8(1) << 3)
	h := holder{v: u8 + 1}
	var e any = uint8(4)
	fmt.Println(h.v, e == u8+1)
	m := map[any]int{bb - 1: 1}
	ch := make(chan any, 1)
	ch <- i8 - 1
	fmt.Println(m, <-ch, gen(nm+"y"))
	return bb + 1
}

// POSITIVE -- panic's parameter is an interface.
func panics() {
	panic(bb + 1)
}

// CONTROL -- a typed destination converts the constant implicitly, and arithmetic, an index and a
// comparison of two integers read only its value: the expression keeps its Go text.
func typedSlots(s []int) (uint8, bool) {
	var local = u8 + 1
	total := local + (u8 + 2)
	return total, s[u8+1] == 0 && local == u8+1
}

// POSITIVE -- an untyped step past int64.
func pastInt64() {
	fmt.Println((1<<100)>>98, (1<<64)%1000, -(1<<64)>>60)
	var f = float64(1 << 70 >> 68)
	var min int64 = -(1 << 63)
	var x uint32 = (1 << 64) >> 40
	var md mode = (1 << 64) >> 40
	fmt.Println(f, min, x, md)
}

// CONTROL -- every step fits 64 bits: the operators stay.
func within64() {
	var keep int64 = -(1 << 40)
	var top int64 = -(1<<63 - 1)
	fmt.Println((1<<40)>>38, keep, top)
}

// POSITIVE -- literal arithmetic C# refuses, and a shift of a float literal.
func refused() {
	var h uint64 = 0xffffffff * 0xffffffff
	var sum uint64 = 4000000000 + 4000000000
	fmt.Println(h, sum, 1.0<<3)
}

// POSITIVE -- a shift of a step that C# computes in int32, dropping bits without an error.
func shifted(x uint32, u uint, w uint64) {
	fmt.Println(x == 4096*15<<16, u == (8<<10)<<26, w == 7%0xff<<30, w+(65536<<7)>>38)
}

// CONTROL -- a literal shifted by itself, a step within int32, and one beside a long: unchanged.
const lowBits = 0x0F

func pastInt32(x uint32, w uint64, i int64) {
	println(w == 0xF0000000|lowBits, w == 0xF0000000/16, w&(0xF0000000>>4), x == 7%0x80000000)
	println(w == lowBits|0x80000000<<4, i == 0xF0000000%1000)
}

type word uintptr
type mode32 uint32

func besideAWord(x word, p uintptr, d mode32) word {
	println(x-(1<<32-1), (1<<32-1)-x, x >= (1<<31-1)*2, x&^(1<<32-1), p-(1<<32-1), word(1<<32-1))
	x += 1<<32 - 1
	x |= 1<<32 - 1
	said := mode32(1) + (1<<31 - 1)
	println(d-(1<<31-1), said)
	println(d*(1<<deep>>20-1))
	return 1<<32 - 1
}

func refusedSteps(s int32, x uint32, b uint8, w uint64, d uint) {
	const past = 1<<40 + 4
	println(s == 100/0x80000000+7, x == (5-0x80000003)+0x80000004, b == (4096&^1024)>>9, mode(x) == (lowBits+1)>>36)
	println(w == (31>>36)<<5, d == -5&7, x == (past-1)&7, w == lowBits&^(past-1))
}

func refusedStepsControls(s int32, x uint32, b uint8, w uint64) {
	const past = 1<<40 + 4
	println(s == 1024>>3|1, x == lowBits>>2, b == lowBits&3, x == past&7, w == past>>9, s == 3&^1)
}

func shiftedControls(x uint32, w uint64) {
	fmt.Println(x == 3<<30, x == 1024*3<<4, w > (1<<32)-2, 1024*3>>4)
}

type level uint8

const deep uint = 40
const near level = 5

func countsWithAType(f float64, b uint8, x uint32, w uint64) {
	f += 1<<deep - 1
	var c uint32 = 3 + 1<<near
	var d uint32 = 1 - 1<<near + 40
	b -= 1<<near - 1
	b = uint8(128) >> uint(^int(-3))
	println(f == 1<<uint8(40), c, d, b, w == 1<<near, min(w, 1<<near+4))
}

type cplx complex128

const halfComplex complex128 = 0.5
const halfPart float32 = 0.5

func negatedComplex(z complex128) (any, any, complex64) {
	println(-halfComplex*z, -2i*z)
	return -cplx(0.5), complex(max(halfPart, 1), 0), max(1.5, 2)
}

func countsWithATypeControls(f float64, x uint32) {
	println(f == 1<<4, x == 3+1<<5, x == 3+1<<uint8(5))
}

// CONTROL -- uint arithmetic that stays in uint32, and an integer shift: unchanged.
func accepted() {
	var keep uint64 = 0xffffffff - 1
	var step uint64 = 4000000000 + 4000000000 - 4000000000
	var wide int64 = 0x7fffffff + 1 - 1
	fmt.Println(keep, step, wide, 1<<3)
}

// POSITIVE -- a native-int bitwise operation whose left operand leads with a sign.
func signLed(n int) {
	x := -8 & 0xff
	fmt.Println(x, -7^3, []int{-1 & 7}, (-7)&3, -(7)&3, n&(-8|3), -7&n)
}

// CONTROL -- the sign on the right, a negated variable, and a sized target were right: unchanged.
func signLedControls(n int) {
	var a int32 = -8 & 0xff
	var b int64 = -8 & 0xff
	fmt.Println(a, b, 0xff&-8, -n&3)
}

// POSITIVE -- the int64 minimum as the operand of a larger constant.
func int64Minimum() {
	fmt.Println(-0x8000000000000000>>63, -(0x8000000000000000)>>63)
	var m int64 = -(9223372036854775808)
	var s int8 = -0x8000000000000000 >> 60
	fmt.Println(m, s)
}

// CONTROL -- the int64 minimum alone, and the literal one above it.
func int64MinimumAlone() {
	var m int64 = -0x8000000000000000
	fmt.Println(m, -0x8000000000000000, -0x7fffffffffffffff>>62)
}

// POSITIVE -- a constant right shift C# would take at the wrong width.
func shiftWidth() {
	var hi int16 = 0x12345678 >> 16
	var s int8 = 0x4000000000000000 >> 60
	var md mode = 300 >> 40
	var b uint8 = -(-0x4000000000000000 >> 60)
	const big = 1 << 62
	var nb int8 = big >> 60
	var w32 uint32 = big >> 31
	var nm mode = big >> 31
	const small = 300
	var nc mode = small >> 40
	fmt.Println(hi, s, md, b, nb, w32, nm, nc, 300>>40)
}

// CONTROL -- a count below the width C# shifts at, and a named constant, whose wrapper takes any count.
func shiftWidthControls() {
	var hi int16 = 0x1234 >> 4
	var w int64 = 300 >> 40
	const big = 1 << 62
	fmt.Println(hi, w, 300>>8, big>>70, 0x4000000000000000>>62)
}

// POSITIVE -- builtin min and max infer their C# type from the arguments.
func minMax() {
	show(min(u8+1, 9))
	show(max(i8-1, -9))
	fmt.Println(gen(max(u8+1, u8)))
}

// CONTROL -- an int call has no narrow constant to lose.
func minMaxControls() {
	show(min(int(u8)+1, 9))
}

func main() {
	signLed(5)
	signLedControls(5)
	int64Minimum()
	int64MinimumAlone()
	shiftWidth()
	shiftWidthControls()
	minMax()
	minMaxControls()
	typeSlots()
	typedSlots([]int{1, 2, 3, 4, 5, 6})
	pastInt64()
	within64()
	refused()
	shifted(1, 2, 3)
	shiftedControls(1, 2)
	pastInt32(1, 2, 3)
	besideAWord(1, 2, 3)
	refusedSteps(1, 2, 3, 4, 5)
	refusedStepsControls(1, 2, 3, 4)
	accepted()
	panics()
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

	return readGenerated(t, filepath.Join(options.go2csPath, "src", "example.com", "constexpr", "main.cs"))
}

// TestNarrowConstantTakesItsGoTypeInATypeSlot requires the cast in every slot that hands the constant over
// with its type, and its absence where the destination is typed or only the value is read.
func TestNarrowConstantTakesItsGoTypeInATypeSlot(t *testing.T) {
	isolateConverterPathGlobals(t)

	cs := convertConstExprFixture(t)
	slots := funcBody(t, cs, "typeSlots(")

	for _, want := range []string{
		"(any)((uint8)((uint8)3 + 1))",
		"gen((uint16)((uint16)1 + 1))",
		"show((uint8)(u8 * 2))",
		"show((int8)(-i8))",
		"show((int8)(((int8)1 << 3)))",
		"new holder(v: (uint8)(u8 + 1))",
		"AreEqual(e, (uint8)(u8 + 1))",
		"[(byte)(bb - 1)] = 1",
		"((int8)(i8 - 1))",
		"gen(nm + \"y\"u8)",
		"return (byte)(bb + 1);",
	} {
		if !strings.Contains(slots, want) {
			t.Errorf("the constant does not carry its Go type, want %q:\n%s", want, slots)
		}
	}

	if panics := funcBody(t, cs, "panics("); !strings.Contains(panics, "panic((byte)(bb + 1))") {
		t.Errorf("panic's argument is boxed as an int32:\n%s", panics)
	}

	// CONTROLS: nothing here observes the C# type of the constant.
	typed := funcBody(t, cs, "typedSlots(")

	for _, want := range []string{"local = u8 + 1;", "(u8 + 2)", "s[u8 + 1]", "local == u8 + 1"} {
		if !strings.Contains(typed, want) {
			t.Errorf("a typed or value-only consumer no longer reads %q:\n%s", want, typed)
		}
	}

	if strings.Contains(typed, "(uint8)(u8 + 1)") || strings.Contains(typed, "(uint8)(u8 + 2)") {
		t.Errorf("a constant was cast where its C# type is not observed:\n%s", typed)
	}
}

// TestConstantStepPastInt64FoldsToGoValue requires Go's value where a step of the constant has no 64-bit
// rendering, and the operators where every step has one.
func TestConstantStepPastInt64FoldsToGoValue(t *testing.T) {
	isolateConverterPathGlobals(t)

	cs := convertConstExprFixture(t)
	past := funcBody(t, cs, "pastInt64(")

	for _, want := range []string{
		"(nint)(4L), (nint)(616L), (nint)(-16L)",
		"(float64)(4D)",
		"min = -9223372036854775808L;",
		"x = unchecked((uint32)(16777216UL));",
		"md = (mode)(16777216UL);",
	} {
		if !strings.Contains(past, want) {
			t.Errorf("the constant is not folded to Go's value, want %q:\n%s", want, past)
		}
	}

	if strings.Contains(past, "<<") || strings.Contains(past, "Rsh(") {
		t.Errorf("a shift past int64 is still evaluated in C#:\n%s", past)
	}

	// CONTROLS: a step that fits 64 bits is rendered as a 64-bit literal and keeps its operators. So does
	// a sign over an operand that fits int64 although a step inside it does not, `-(1<<63 - 1)`: the
	// operand folds and the sign stays written, as time.go's `t.ext = -(1<<63 - 1)` reads in the corpus.
	within := funcBody(t, cs, "within64(")

	for _, want := range []string{"(1099511627776L) >> 38", "-(1099511627776L)", "top = -(9223372036854775807L);"} {
		if !strings.Contains(within, want) {
			t.Errorf("a constant whose steps fit 64 bits was folded, want %q:\n%s", want, within)
		}
	}
}

// TestLiteralArithmeticCSharpRefusesFolds requires the fold where C# refuses a step of literal arithmetic,
// the integer spelling of a shifted float literal, and the Go text everywhere else.
func TestLiteralArithmeticCSharpRefusesFolds(t *testing.T) {
	isolateConverterPathGlobals(t)

	cs := convertConstExprFixture(t)
	refused := funcBody(t, cs, "refused(")

	for _, want := range []string{
		"h = 18446744065119617025UL;",
		"sum = 8000000000UL;",
		"(nint)(1 << 3)",
	} {
		if !strings.Contains(refused, want) {
			t.Errorf("the refused arithmetic is not folded, want %q:\n%s", want, refused)
		}
	}

	if strings.Contains(refused, "1.0D") {
		t.Errorf("a float literal is still the left operand of a shift (CS0019):\n%s", refused)
	}

	// CONTROLS: arithmetic C# evaluates to Go's value keeps its operators.
	accepted := funcBody(t, cs, "accepted(")

	for _, want := range []string{"0xffffffffU - 1", "8000000000L - 4000000000U", "2147483648L - 1", "(nint)(1 << 3)"} {
		if !strings.Contains(accepted, want) {
			t.Errorf("arithmetic C# accepts was changed, want %q:\n%s", want, accepted)
		}
	}
}

// TestShiftOfAStepPastInt32Folds requires the fold where C# shifts a step in int32: it drops the high bits with no error,
// and `x == 4096*15<<16` was false for the uint32 that Go finds equal. A right shift there takes its count modulo 32.
func TestShiftOfAStepPastInt32Folds(t *testing.T) {
	isolateConverterPathGlobals(t)

	cs := convertConstExprFixture(t)
	shifted := funcBody(t, cs, "shifted(")

	for _, want := range []string{"x == unchecked((uint32)(4026531840UL))", "u == unchecked((nuint)(549755813888UL))", "w == 7516192768UL", "w + 0UL"} {
		if !strings.Contains(shifted, want) {
			t.Errorf("the shifted step is computed in C#'s int, want %q:\n%s", want, shifted)
		}
	}

	controls := funcBody(t, cs, "shiftedControls(")

	for _, want := range []string{"x == (uint32)3 << 30", "x == 1024 * 3 << 4", "(4294967296L) - 2", "1024 * 3 >> 4"} {
		if !strings.Contains(controls, want) {
			t.Errorf("a form that was right was changed, want %q:\n%s", want, controls)
		}
	}
}

// TestLiteralPastInt32TakesTheConstantsType requires the unsigned suffix on a literal past int32 inside a constant expression,
// whose operands go/types leaves untyped. A shift past uint32 must not run in C#'s `uint`.
func TestLiteralPastInt32TakesTheConstantsType(t *testing.T) {
	isolateConverterPathGlobals(t)

	past := funcBody(t, convertConstExprFixture(t), "pastInt32(")

	for _, want := range []string{"(uint64)(0xF0000000U | (uint64)lowBits)", "w == 0xF0000000U / 16", "0xF0000000U >> 4", "x == 7 % 0x80000000U", "i == 0xF0000000L % 1000"} {
		if !strings.Contains(past, want) {
			t.Errorf("the literal does not take the type of the constant, want %q:\n%s", want, past)
		}
	}

	if strings.Contains(past, "0x80000000U << 4") {
		t.Errorf("a shift past uint32 runs in C#'s uint and loses the high bits:\n%s", past)
	}
}

// TestWidenedConstBesideADefinedUintptrNamesTheType requires the cast of a widened constant to name the defined type over uintptr
// whose value is its other operand, and the defined type that the constant says itself. Every other cast stays as it was.
func TestWidenedConstBesideADefinedUintptrNamesTheType(t *testing.T) {
	isolateConverterPathGlobals(t)

	words := funcBody(t, convertConstExprFixture(t), "besideAWord(")

	for _, want := range []string{
		"x - ((word)((uintptr)(4294967296L - 1)))", "((word)((uintptr)(4294967296L - 1))) - x", "x >= (word)((uintptr)((2147483648L - 1) * 2))",
		"x & ~(word)((uintptr)(4294967296L - 1))", "p - ((uintptr)(4294967296L - 1))", "x += (word)((uintptr)(4294967296L - 1))",
		"x |= (word)((uintptr)(4294967296L - 1))", "(mode32)((uint32)(((mode32)1) + ((uint32)(2147483648L - 1))))",
		"d - ((uint32)(2147483648L - 1))", "d * ((uint32)(", "return (uintptr)(4294967296L - 1)",
	} {
		if !strings.Contains(words, want) {
			t.Errorf("want %q:\n%s", want, words)
		}
	}
}

// TestConstantOperatorsThatCSharpRefusesFold requires the value of a constant whose type holds it while C# refuses the operators:
// a literal past int32 in an int32, a step below zero beside one in an unsigned type, a shift by the width of the type of what is
// computed, a shift by 32 or more beside another step, and a bitwise step on a number that the type does not hold.
func TestConstantOperatorsThatCSharpRefusesFold(t *testing.T) {
	isolateConverterPathGlobals(t)

	cs := convertConstExprFixture(t)
	refused := funcBody(t, cs, "refusedSteps(")

	for _, want := range []string{"s == (int32)(7L)", "x == (uint32)(6UL)", "b == (uint8)(8UL)", "(mode)(0UL)", "w == 0UL", "d == (nuint)(3UL)", "(uint32)(3UL)", "& ~(uint64)("} {
		if !strings.Contains(refused, want) {
			t.Errorf("C# refuses the operators of the constant, want %q:\n%s", want, refused)
		}
	}

	controls := funcBody(t, cs, "refusedStepsControls(")

	for _, want := range []string{"1024 >> 3 | 1", "(uint32)lowBits >> 2", "(uint8)lowBits & 3", "(uint32)past & 7", "(uint64)past >> 9", "3 & ~1"} {
		if !strings.Contains(controls, want) {
			t.Errorf("a constant whose operators C# takes was folded, want %q:\n%s", want, controls)
		}
	}
}

// TestShiftByACountWithATypeKeepsGosValue requires the value of the whole constant where it is a float, for C# shifts in 32 bits, and
// the constant's own type on the literal where the count is no C# constant and the constant has no sign.
func TestShiftByACountWithATypeKeepsGosValue(t *testing.T) {
	isolateConverterPathGlobals(t)

	cs := convertConstExprFixture(t)
	counts := funcBody(t, cs, "countsWithAType(")

	for _, want := range []string{"f += 1099511627775D;", "f == 1099511627776D", "c = (uint32)(3 + ((uint32)1 << (int)(near)))", "d = (uint32)(9UL)", "b -= (uint8)(", "b = (uint8)(((uint8)128 >> ", "w == (uint64)1 << (int)(near)", "min(w, (uint64)(((uint64)1 << (int)(near)) + 4))"} {
		if !strings.Contains(counts, want) {
			t.Errorf("a shift by a count that has a type lost Go's value or type, want %q:\n%s", want, counts)
		}
	}

	controls := funcBody(t, cs, "countsWithATypeControls(")

	if want := "f == 1 << 4, x == 3 + (1 << 5), x == (uint32)(3 + (1 << (int)((uint8)5)))"; !strings.Contains(controls, want) {
		t.Errorf("a shift that C# computes as a constant was changed, want %q:\n%s", want, controls)
	}
}

// TestNegatedComplexConstantIsOneOperand requires the parentheses around the two parts that a negated complex constant is written
// with, for `-0.5D + 0D.i() * z` multiplies the second part alone, and the constant's own type where the slot is an interface.
func TestNegatedComplexConstantIsOneOperand(t *testing.T) {
	isolateConverterPathGlobals(t)

	cs := convertConstExprFixture(t)
	negated := funcBody(t, cs, "negatedComplex(")

	for _, want := range []string{"/* -halfComplex */ (-0.5D + 0D.i()) * z", "/* -2i */ (-2D).i() * z", "(cplx)(-0.5D + 0D.i())", "(complex64)1F", ", 2F)"} {
		if !strings.Contains(negated, want) {
			t.Errorf("a complex constant lost its parentheses or its type, want %q:\n%s", want, negated)
		}
	}
}

// TestSignLedConstantOperandIsParenthesized requires the parentheses that keep a cast of a signed constant a
// cast: `(nint)-8 & 0xff` reads as `nint` minus 8 (CS0075).
func TestSignLedConstantOperandIsParenthesized(t *testing.T) {
	isolateConverterPathGlobals(t)

	cs := convertConstExprFixture(t)
	led := funcBody(t, cs, "signLed(")

	for _, want := range []string{
		"nint x = (nint)((nint)(-8) & 0xff);",
		"(nint)((nint)(-7) ^ 3)",
		"(nint)((nint)(-1) & 7)",
		"(nint)((nint)(-(7)) & 3)",
		"(nint)((nint)(-8) | 3)",
		"(nint)(-7) & n",
	} {
		if !strings.Contains(led, want) {
			t.Errorf("the signed left operand is not parenthesized under its cast, want %q:\n%s", want, led)
		}
	}

	if strings.Contains(led, "(nint)-") || strings.Contains(led, "(nint)+") {
		t.Errorf("a cast is followed by a bare sign, which C# reads as a subtraction:\n%s", led)
	}

	// CONTROLS: these compiled, and keep their text.
	controls := funcBody(t, cs, "signLedControls(")

	for _, want := range []string{"a = (int32)(-8 & 0xff);", "b = (int64)(-8 & 0xff);", "(nint)(0xff & (nint)(-8))", "-n & 3"} {
		if !strings.Contains(controls, want) {
			t.Errorf("a form that was right was changed, want %q:\n%s", want, controls)
		}
	}
}

// TestInt64MinimumOperandRendersSigned requires the signed 64-bit literal for the int64 minimum where it is
// the operand of a larger constant: its magnitude alone is unsigned in C#, which has no unary minus for it
// (CS0023).
func TestInt64MinimumOperandRendersSigned(t *testing.T) {
	isolateConverterPathGlobals(t)

	cs := convertConstExprFixture(t)
	minimum := funcBody(t, cs, "int64Minimum(")

	for _, want := range []string{
		"(nint)(unchecked((nint)(-9223372036854775808L)) >> 63), (nint)(unchecked((nint)(-9223372036854775808L)) >> 63)",
		"m = -9223372036854775808L;",
		"s = (int8)((unchecked((nint)(-9223372036854775808L))).Rsh((uint64)60));",
	} {
		if !strings.Contains(minimum, want) {
			t.Errorf("the int64 minimum is not a signed literal, want %q:\n%s", want, minimum)
		}
	}

	if strings.Contains(minimum, "nuint") {
		t.Errorf("the int64 minimum is still a negated unsigned literal:\n%s", minimum)
	}

	// CONTROLS: the literal alone, and the one above the minimum, were right.
	alone := funcBody(t, cs, "int64MinimumAlone(")

	for _, want := range []string{"m = -9223372036854775808L;", "unchecked((nint)(-9223372036854775808L))", "(nint)(-unchecked((nint)0x7fffffffffffffffL) >> 62)"} {
		if !strings.Contains(alone, want) {
			t.Errorf("a form that was right was changed, want %q:\n%s", want, alone)
		}
	}
}

// TestConstantRightShiftKeepsTheOperandsWidth requires golib's guard at the literal's own width where C#
// would cut the operand to the shift's type first, or mask the count, and the operator everywhere else.
func TestConstantRightShiftKeepsTheOperandsWidth(t *testing.T) {
	isolateConverterPathGlobals(t)

	cs := convertConstExprFixture(t)
	width := funcBody(t, cs, "shiftWidth(")

	for _, want := range []string{
		"hi = (int16)((0x12345678).Rsh((uint64)16));",
		"s = (int8)((unchecked((nint)0x4000000000000000L)).Rsh((uint64)60));",
		"md = (mode)(uint32)((300).Rsh((uint64)40));",
		"b = unchecked((uint8)(4UL));",
		"nb = (int8)(((int64)(big)).Rsh((uint64)60));",
		"(nint)((300).Rsh((uint64)40))",
		"w32 = (uint32)(big >> 31);",
		"nm = (mode)(uint32)(big >> 31);",
		"nc = (mode)(uint32)(small >> 40);",
	} {
		if !strings.Contains(width, want) {
			t.Errorf("the shift does not run at the operand's width, want %q:\n%s", want, width)
		}
	}

	// CONTROLS: C# computes these as Go does, and a named constant's wrapper takes any count.
	controls := funcBody(t, cs, "shiftWidthControls(")

	for _, want := range []string{"hi = (int16)(0x1234 >> 4);", "w = ((int64)300 >> 40);", "(nint)(300 >> 8)", "(nint)(unchecked((nint)0x4000000000000000L) >> 62)"} {
		if !strings.Contains(controls, want) {
			t.Errorf("a shift C# computes correctly was changed, want %q:\n%s", want, controls)
		}
	}

	if strings.Contains(controls, "Rsh(") {
		t.Errorf("a shift C# computes correctly took the guard:\n%s", controls)
	}
}

// TestNarrowConstantArgumentOfMinMaxIsCast requires the cast on a narrow constant expression passed to
// builtin min or max, whose C# type argument is inferred from it, once and not twice.
func TestNarrowConstantArgumentOfMinMaxIsCast(t *testing.T) {
	isolateConverterPathGlobals(t)

	cs := convertConstExprFixture(t)
	minMax := funcBody(t, cs, "minMax(")

	for _, want := range []string{
		"show(min((uint8)(u8 + 1), (uint8)9));",
		"show(max((int8)(i8 - 1), (int8)(-9)));",
		"gen(max((uint8)(u8 + 1), u8))",
	} {
		if !strings.Contains(minMax, want) {
			t.Errorf("min or max infers int from a narrow constant, want %q:\n%s", want, minMax)
		}
	}

	if strings.Contains(minMax, "(int8)((int8)") {
		t.Errorf("an untyped constant argument was cast twice:\n%s", minMax)
	}

	// CONTROL: an int call has no narrow constant.
	if controls := funcBody(t, cs, "minMaxControls("); !strings.Contains(controls, "show(min((nint)u8 + 1, 9));") {
		t.Errorf("an int call was changed:\n%s", controls)
	}
}
