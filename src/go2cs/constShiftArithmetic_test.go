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
