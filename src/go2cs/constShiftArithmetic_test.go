// constShiftArithmetic_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards constant arithmetic around a shift by a named untyped constant, `var mask uint32 = 1<<bits - 1`: a constant in
// Go, an `int` computed at run time in C#, so the whole takes the type of its slot (int32ConstShiftCastType), once,
// also where the place of the operand casts it. The controls have an `int` that converts by itself, or no such shift.

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestArithmeticAroundAConstantShiftTakesItsSlotsType(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()

	writeModuleFile(t, filepath.Join(root, "app", "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(root, "app", "main.go"), `package main

import "fmt"

const bits = 9

type W uint32

var wide uint32 = (1 << bits) - 1
var named W = 1<<bits - 1
var narrow uint8 = 1<<(bits-5) - 1
var shifted uint32 = (1<<bits - 1) << 2

var plainInt int = 1<<bits - 1
var signed int64 = 1<<bits - 1
var bare uint32 = bits - 1
var alone uint32 = 1 << bits

func and(x uint32) uint32  { return x & (1<<bits - 1) }
func times(x uint32) uint32 { return (1<<bits - 1) * x }
func by(n uint) uint32     { return (1<<bits - 1) << n }
func address(p uintptr) uintptr { return p &^ (1<<bits - 1) }

func main() {
	fmt.Println(wide, named, narrow, shifted, plainInt, signed, bare, alone, and(1), times(1), by(1), address(1), uint32(1<<bits-1))
}
`)

	cs := readGenerated(t, filepath.Join(convertFieldAccessModule(t, root), "main.cs"))

	for _, want := range []string{
		"uint32 wide = (uint32)((1 << (int)(bits)) - 1);",
		"W named = (uint32)((1 << (int)(bits)) - 1);",
		"uint8 narrow = (uint8)((1 << (int)(bits - 5)) - 1);",
		"uint32 shifted = (uint32)((((1 << (int)(bits)) - 1) << 2));",
		"return x & (uint32)((1 << (int)(bits)) - 1);",
		"return (uint32)((1 << (int)(bits)) - 1) * x;",
		"return ((uint32)((1 << (int)(bits)) - 1)).Lsh(n);",
		"& ~(uintptr)((1 << (int)(bits)) - 1)",
		"evalᴛ4, (uint32)((1 << (int)(bits)) - 1))",
		// Controls
		"nint plainInt = (1 << (int)(bits)) - 1;",
		"int64 signed = (1 << (int)(bits)) - 1;",
		"uint32 bare = bits - 1;",
		"uint32 alone = ((uint32)1 << (int)(bits));",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want %q in:\n%s", want, cs)
		}
	}
}

// Guards the values the operators cannot give: C#'s `int` wraps, and a cast of it to 64 bits extends its sign, so
// `var v uint64 = 1<<b30 * 3` was 18446744072635809792. Such a constant is its value (unsignedConstShiftNeedsFold).
func TestArithmeticAroundAConstantShiftKeepsItsValue(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()

	writeModuleFile(t, filepath.Join(root, "app", "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(root, "app", "main.go"), `package main

import "fmt"

const (
	b3  = 3
	b30 = 30
	b32 = 32
	b52 = 52
	b63 = 63
)

type U uint64
type P uintptr
type B uint8

var wrapped uint64 = 1 << b30 * 3
var native uint = 1 << b30 * 3
var address uintptr = 1 << b30 * 3
var complement float64 = ^(1 << b63)
var masked int = 1 << b30 >> b32
var step uint32 = 1 << b63 >> b32
var bitwise U = 1<<b3 | 1<<b30
var mixed uint64 = (1<<b30 + 1<<b3) | 1<<b3
var narrow B = 1 << b30 >> 28

var narrower uint32 = 1 << b30 * 3
var wide uint64 = 1<<b52 - 1
var low uint64 = 1<<b30 - 1
var both uint64 = 1<<b3 | 1<<b30

func xor(p uintptr) uintptr { return (1 << b30 * 3) ^ p }
func shift(n uint) P         { var v P = ((2 + 1<<b30) * 2) >> n; return v }
func add(p P) P              { return p + (1<<b3 - 1) }

func main() {
	fmt.Println(wrapped, native, address, complement, masked, step, bitwise, mixed, narrow, narrower, wide, low, both, xor(5), shift(1), add(1))
}
`)

	cs := readGenerated(t, filepath.Join(convertFieldAccessModule(t, root), "main.cs"))

	for _, want := range []string{
		"uint64 wrapped = 3221225472UL;",
		"nuint native = (nuint)(3221225472UL);",
		"uintptr address = (uintptr)(3221225472UL);",
		"float64 complement = /* ^(1 << b63) */ -9.223372036854776e+18D;",
		"nint masked = (nint)(0L);",
		"uint32 step = (uint32)(2147483648UL);",
		"U bitwise = (U)(1073741832UL);",
		"uint64 mixed = 1073741832UL;",
		"B narrow = (B)(4UL);",
		"(uintptr)(3221225472UL) ^ p",
		"(P)((uintptr)(2147483652UL))",
		"(P)((uintptr)(7UL))",
		// Controls: the operators compute Go's value
		"uint32 narrower = (uint32)((1 << (int)(b30)) * 3);",
		"uint64 wide = (uint64)(4503599627370496L - 1);",
		"uint64 low = (uint64)((1 << (int)(b30)) - 1);",
		"uint64 both = (uint64)(1 << (int)(b3) | 1 << (int)(b30));",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want %q in:\n%s", want, cs)
		}
	}
}

// The complement of a constant that C# reads as an `int` is a negative `int`, which converts to no unsigned 64-bit type:
// `x &^ (1<<3 - 1)` was CS0019 for a uint64. And a constant whose own arithmetic leaves int32 on the way is a `long`
// to C#: beside a named 32-bit type, `h + (1<<31 - 1)` was computed in 64 bits.
func TestConstantOperandTakesTheWidthOfTheOther(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()

	writeModuleFile(t, filepath.Join(root, "app", "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(root, "app", "main.go"), `package main

import "fmt"

type U uint64
type H uint32

const shift = 4

func masks(w uint64, u U, h H, n uint32) {
	fmt.Println(w &^ (7), w &^ (1<<3 - 1), u &^ (1<<3 - 1), w &^ (8 | 1), w &^ (1<<40 - 1), n &^ (1<<3 - 1))
	fmt.Println(h + (1<<31 - 1), h == 1<<31-1, n + (1<<31 - 1))
	h -= 1<<31 - 1
	fmt.Println(h, []H{1<<31 - 1}, w &^ (1<<shift - 1))
}

func main() { masks(9, 9, 9, 9) }
`)

	cs := readGenerated(t, filepath.Join(convertFieldAccessModule(t, root), "main.cs"))

	for _, want := range []string{
		"w & ~(uint64)(7)",
		"w & ~(uint64)((1 << 3) - 1)",
		"w & ~((uint64)(1099511627776L - 1))",
		"u & ~(uint64)((1 << 3) - 1)",
		"h + ((uint32)(2147483648L - 1))",
		"h == (uint32)(2147483648L - 1)",
		"h -= (uint32)(2147483648L - 1);",
		"slice<H>([(uint32)(2147483648L - 1)])",
		// Controls: these had their width
		"w & ~((uint64)(8 | 1))",
		"n & ~((1 << 3) - 1)",
		"n + ((uint32)(2147483648L - 1))",
	} {
		if !strings.Contains(cs, want) {
			t.Errorf("want %q in:\n%s", want, cs)
		}
	}
}
