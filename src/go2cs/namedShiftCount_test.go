// namedShiftCount_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// Guards the count of a shift on a NAMED integer type: an unbounded count reaches the wrapper's generated operator
// WIDENED, as the unnamed guard's count is (shiftCountUint64Operand), never narrowed by an `(int)` cast. An unsigned
// count keeps its full magnitude (Go's `w << (1 << 32)` is 0) and a signed one widens to int64, whose overload
// raises Go's negative-shift panic, in the binary and the compound form alike. The controls keep their emission: a
// literal count, a count masked into range, and an unnamed operand, which takes golib's guard. An UNTYPED constant
// left operand with a named result (io/fs's `m&(1<<uint(31-i))`) shifted through the underlying basic's native,
// count-masking operator until Limitations L21's cure; it now takes the underlying basic's guard (namedUntypedConst-
// ShiftWidth), and its pin asserts the guard and the masking form's absence.

package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestNamedShiftCountIsWidened(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()

	writeModuleFile(t, filepath.Join(root, "app", "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(root, "app", "main.go"), `package main

import "fmt"

type W uint32

func unsignedCount(w W, s uint) W   { return w << s }
func wideCount(w W, s uint64) W     { return w >> s }
func intCount(w W, n int) W         { return w << n }
func compoundUnsigned(w W, s uint) W { w <<= s; return w }
func compoundSigned(w W, n int) W   { w >>= n; return w }

func literalCount(w W) W           { return w << 3 }
func maskedCount(w W, s uint) W    { return w << (s & 31) }
func unnamed(u uint32, s uint) uint32 { return u << s }
func constLeft(m W, i int) bool       { return m&(1<<uint(31-i)) != 0 }

func main() {
	fmt.Println(unsignedCount(1, 1), wideCount(1, 1), intCount(1, 1), compoundUnsigned(1, 1), compoundSigned(1, 1),
		literalCount(1), maskedCount(1, 1), unnamed(1, 1), constLeft(1, 1))
}
`)

	cs := readGenerated(t, filepath.Join(convertFieldAccessModule(t, root), "main.cs"))

	for _, want := range []struct{ fn, form string }{
		{"unsignedCount(", "w << s"},
		{"wideCount(", "w >> s"},
		{"intCount(", "w << (int64)(n)"},
		{"compoundUnsigned(", "w <<= s;"},
		{"compoundSigned(", "w >>= (int64)(n);"},
	} {
		body := funcBody(t, cs, want.fn)

		if !strings.Contains(body, want.form) || strings.Contains(body, "(int)") {
			t.Errorf("a named shift's unbounded count in %s is not passed widened (want %q, no `(int)`):\n%s", want.fn, want.form, body)
		}
	}

	for _, kept := range []struct{ fn, form string }{
		{"literalCount(", "w << 3"},
		{"maskedCount(", "w << (int)(s & 31)"},
		{"unnamed(", "u.Lsh(s)"},
	} {
		if body := funcBody(t, cs, kept.fn); !strings.Contains(body, kept.form) {
			t.Errorf("a control left its emission in %s (want %q):\n%s", kept.fn, kept.form, body)
		}
	}

	if body := funcBody(t, cs, "constLeft("); !strings.Contains(body, "((uint32)1).Lsh(") || strings.Contains(body, "<< (int)(") {
		t.Errorf("an untyped constant shifted into a named type does not take the underlying basic's guard (L21):\n%s", body)
	}
}

// Guards the width of a shift whose LEFT operand is an untyped constant and whose count is bounded by a mask or a
// modulo, in a context that gives the shift Go `int`. The bounded count needs no guard, so the shift is C#'s native
// operator, and a bare literal left it in C#'s 32-bit int: `x := 1 << (n & 63)` read -2147483648 at 31, 1 at 32
// and 256 at 40. The left operand now takes the `(nint)` cast where the bounded shift can leave 32 bits
// (boundedShiftLeavesInt32). The controls keep their emission: a bound the shift cannot leave int32 under, a
// context that is not int, a typed left operand, and an unbounded count, which takes golib's guard.
func TestBoundedShiftOfUntypedConstantRunsAtIntWidth(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()

	writeModuleFile(t, filepath.Join(root, "app", "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(root, "app", "main.go"), `package main

import "fmt"

type Level int

const one = 1

func shortVar(n int) int      { x := 1 << (n & 63); return x }
func maskOf(n int) int        { return 1<<(n&63) - 1 }
func boxed(n int) any         { return any(1 << (n & 63)) }
func opAssign(n int) int      { x := 0; x |= 1 << (n & 63); return x }
func negative(n int) int      { return -1 << (n & 63) }
func named(n int) int         { return one << (n & 63) }
func defined(n int) Level     { var l Level = 1 << (n & 63); return l }
func modulo(u uint) int       { return 1 << (u % 64) }
func maskLeft(n int) int      { return 1 << (63 & n) }
func upTo31(n int) int        { return 1 << (n & 31) }
func bigLiteral(n int) int    { return 0x7fffffff << (n & 1) }
func rightWide(n int) int     { return 1000 >> (n & 63) }

func upTo30(n int) int        { return 1 << (n & 30) }
func upTo7(n int) int         { return 3 << (n & 7) }
func rightNarrow(n int) int   { return 1000 >> (n & 31) }
func asUint(n int) uint       { var u uint = 1 << (n & 63); return u }
func asInt64(n int) int64     { var z int64 = 1 << (n & 63); return z }
func asInt32(n int) int32     { var z int32 = 1 << (n & 31); return z }
func typedLeft(n int) uint64  { return uint64(1) << (n & 63) }
func unbounded(n int) int     { return 1 << n }
func constant() int           { return 1 << 3 }

func main() {
	fmt.Println(shortVar(1), maskOf(1), boxed(1), opAssign(1), negative(1), named(1), defined(1), modulo(1), maskLeft(1),
		upTo31(1), bigLiteral(1), rightWide(1), upTo30(1), upTo7(1), rightNarrow(1), asUint(1), asInt64(1), asInt32(1),
		typedLeft(1), unbounded(1), constant())
}
`)

	cs := readGenerated(t, filepath.Join(convertFieldAccessModule(t, root), "main.cs"))

	for _, want := range []struct{ fn, form string }{
		{"shortVar(", "(nint)1 << (int)(n & 63)"},
		{"maskOf(", "((nint)1 << (int)(n & 63)) - 1"},
		{"boxed(", "(nint)1 << (int)(n & 63)"},
		{"opAssign(", "(nint)1 << (int)(n & 63)"},
		{"negative(", "(nint)(-1) << (int)(n & 63)"},
		{"named(", "(nint)one << (int)(n & 63)"},
		{"defined(", "(Level)((nint)1 << (int)(n & 63))"},
		{"modulo(", "(nint)1 << (int)(u % 64)"},
		{"maskLeft(", "(nint)1 << (int)(63 & n)"},
		{"upTo31(", "(nint)1 << (int)(n & 31)"},
		{"bigLiteral(", "(nint)0x7fffffff << (int)(n & 1)"},
		{"rightWide(", "(nint)1000 >> (int)(n & 63)"},
	} {
		if body := funcBody(t, cs, want.fn); !strings.Contains(body, want.form) {
			t.Errorf("a bounded shift of an untyped constant in %s does not run at int's width (want %q):\n%s", want.fn, want.form, body)
		}
	}

	for _, kept := range []struct{ fn, form string }{
		{"upTo30(", "1 << (int)(n & 30)"},
		{"upTo7(", "3 << (int)(n & 7)"},
		{"rightNarrow(", "1000 >> (int)(n & 31)"},
		{"asUint(", "(nuint)1 << (int)(n & 63)"},
		{"asInt64(", "(int64)1 << (int)(n & 63)"},
		{"asInt32(", "(int32)(1 << (int)(n & 31))"},
		{"typedLeft(", "(uint64)1 << (int)(n & 63)"},
		{"unbounded(", "((nint)1).Lsh("},
		{"constant(", "1 << 3"},
	} {
		body := funcBody(t, cs, kept.fn)

		if !strings.Contains(body, kept.form) || strings.Contains(body, "(nint)1 <<") || strings.Contains(body, "(nint)3 <<") || strings.Contains(body, "(nint)1000 >>") {
			t.Errorf("a control left its emission in %s (want %q, no added cast):\n%s", kept.fn, kept.form, body)
		}
	}
}

// Guards a shift that a bounded count keeps within 32 bits where C# would read its int as one (int32ShiftMisread).
// Arithmetic on it ran in 32 bits, so `(1 << (n & 15)) * 1000000` read -1591738368 at 15 where Go reads 32768000000, and
// an interface or a type parameter took an int32, so `any(1 << (n & 7)).(int)` failed. The controls keep the literal as Go
// writes it: arithmetic that cannot leave 32 bits, an operand C# widens to, and every place that is declared an int.
func TestBoundedShiftIsAnIntWhereItsTypeIsTaken(t *testing.T) {
	isolateConverterPathGlobals(t)

	root := t.TempDir()

	writeModuleFile(t, filepath.Join(root, "app", "go.mod"), "module example.com/fieldaccess\n\ngo 1.24\n")
	writeModuleFile(t, filepath.Join(root, "app", "main.go"), `package main

import "fmt"

type pair struct{ low, high int }

func id[T any](v T) T { return v }
func take(v int) int  { return v }

func product(n int) int       { return (1 << (n & 15)) * 1000000 }
func sum(n int) int           { return 1<<(n&30) + 1<<(n&30) }
func deep(n int) int          { return (1<<(n&15) - 1) * 65536 * 4 }
func negated(n int) int       { return -(1 << (n & 30)) * 3 }
func inverted(n int) int      { return ^(1 << (n & 15)) * 1000000 }
func again(n int) int         { return 1 << (n & 15) << (n & 31) }
func further(n int, m uint) int { return (1 << (n & 7)) << m }
func right(n int) int         { return (1000000 >> (n & 3)) * (1 << (n & 15)) }
func argument(n int) int      { return take((1 << (n & 15)) * 1000000) }
func boxed(n int) any         { return 1 << (n & 7) }
func generic(n int) any       { return id(1 << (n & 7)) }
func smallest(n int) any      { return min(1<<(n&7), 5) }
func elements(n int) []any    { return []any{1 << (n & 7)} }
func equal(n int, a any) bool { return a == 1<<(n&7) }

func mask(n int) int               { return 1<<(n&7) - 1 }
func small(n int) int              { return (1<<(n&7) | 3) * 1000 }
func beside(n, base int) int       { return base + 1<<(n&7) }
func times(n, base int) int        { return base * (1 << (n & 30)) * 4 }
func indexed(n int, s []int) int   { return s[1<<(n&3)] }
func compared(n, x int) bool       { return 1<<(n&7) == x }
func literal(n int) ([]int, pair)  { return []int{1 << (n & 3)}, pair{low: 1 << (n & 7), high: 2} }
func converted(n int) uint8        { return uint8(int(1<<(n&7)) + n) }
func passed(n int) int             { return take(1 << (n & 7)) }
func constant() any                { return 1 << 3 }

func main() {
	fmt.Println(product(1), sum(1), deep(1), negated(1), inverted(1), again(1), further(1, 2), right(1), argument(1), boxed(1), generic(1),
		smallest(1), elements(1), equal(1, 2), mask(1), small(1), beside(1, 2), times(1, 2), indexed(1, []int{1, 2, 3}),
		compared(1, 2), converted(1), passed(1), constant())
	fmt.Println(literal(1))
}
`)

	cs := readGenerated(t, filepath.Join(convertFieldAccessModule(t, root), "main.cs"))

	for _, want := range []struct{ fn, form string }{
		{"product(", "((nint)1 << (int)(n & 15)) * 1000000"},
		{"sum(", "((nint)1 << (int)(n & 30)) + ((nint)1 << (int)(n & 30))"},
		{"deep(", "(((nint)1 << (int)(n & 15)) - 1) * 65536 * 4"},
		{"negated(", "-((nint)1 << (int)(n & 30)) * 3"},
		{"inverted(", "~((nint)1 << (int)(n & 15)) * 1000000"},
		{"again(", "((nint)1 << (int)(n & 15)) << (int)(n & 31)"},
		{"further(", "((nint)1 << (int)(n & 7)).Lsh(m)"},
		{"right(", "((nint)1000000 >> (int)(n & 3)) * ((nint)1 << (int)(n & 15))"},
		{"argument(", "take(((nint)1 << (int)(n & 15)) * 1000000)"},
		{"boxed(", "(nint)1 << (int)(n & 7)"},
		{"generic(", "id((nint)1 << (int)(n & 7))"},
		{"smallest(", "min((nint)1 << (int)(n & 7), 5)"},
		{"elements(", "(nint)1 << (int)(n & 7)"},
		{"equal(", "(nint)1 << (int)(n & 7)"},
	} {
		if body := funcBody(t, cs, want.fn); !strings.Contains(body, want.form) {
			t.Errorf("a bounded shift read as C#'s int in %s (want %q):\n%s", want.fn, want.form, body)
		}
	}

	for _, fn := range []string{"mask(", "small(", "beside(", "times(", "indexed(", "compared(", "literal(", "converted(", "passed("} {
		if body := funcBody(t, cs, fn); strings.Contains(body, "(nint)1 <<") || !strings.Contains(body, "1 << (int)(n & ") {
			t.Errorf("a control left its emission in %s (no added cast wanted):\n%s", fn, body)
		}
	}

	if body := funcBody(t, cs, "constant("); strings.Contains(body, "(nint)1 <<") {
		t.Errorf("a constant shift takes no cast on its operand:\n%s", body)
	}
}
