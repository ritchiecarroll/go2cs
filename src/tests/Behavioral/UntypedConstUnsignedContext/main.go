package main

import "fmt"

// An untyped integer literal that falls outside int32 inside a constant
// arithmetic expression (`0x7ffffffff + 1`) takes its type from the
// expression's TARGET. Go types only the outermost expression, so the literal
// itself stays untyped; the C# literal must still pick its suffix from the
// target. An unsigned target needs an unsigned literal, because a signed
// `long`/`nint` operand does not convert to `ulong`. This is the
// encoding/protowire test-table shape in google.golang.org/protobuf.

type varint struct {
	inVal   uint64
	wantVal uint64
	wantCnt int
}

func take(u uint64) uint64 { return u }

func take32(u uint32) uint32 { return u }

type mode uint32

func main() {
	// Out of int32, fits int64, uint64 target: struct field, var, call argument.
	a := varint{inVal: 0x7ffffffff + 1, wantVal: 0x3ffffffffff + 1, wantCnt: 6}
	var d uint64 = 0x7ffffffff + 1
	g := take(0x7ffffffff * 2)
	m := varint{inVal: 0x7fffffffffffffff + 1}
	fmt.Println(a.inVal, a.wantVal, a.wantCnt, d, g, m.inVal)

	// Beyond int64, uint64 target: the literal is already unsigned; it must not
	// carry a native-width prefix. A uintptr target keeps the native width.
	var j uint64 = 0xffffffffffffffff - 1
	k := take(0xfffffffffffffff0 + 1)
	var u uintptr = 0xfffffffffffffff0 + 1
	fmt.Println(j, k, u)

	// Controls that already emit correctly: a literal that fits int32, a signed
	// target (folded), a float target, and a literal typed by its own context.
	b := varint{inVal: 0xfffffff + 1}
	var e int64 = 0x7ffffffff + 1
	var h float64 = 0x7ffffffff + 1
	var i uint64 = 0x7ffffffff
	fmt.Println(b.inVal, e, h, i)

	// Every operand fits int32 but the arithmetic does not: C# evaluates such a
	// constant in int and rejects it at compile time (CS0220), where Go evaluates
	// it exactly in the target type. Unsigned targets of every width, a call
	// argument and a named type.
	var f uint32 = 0x7fffffff + 1
	var f2 uint32 = 65536 * 65535
	var w uint64 = 0x7fffffff * 4
	var p uintptr = 0x7fffffff + 1
	var nm mode = 0x7fffffff + 1
	n := take32(0x7fffffff + 1)
	fmt.Println(f, f2, w, p, nm, n)

	// Controls that already compile: trees whose overflowing subtree is untyped
	// and already folded (f3, q), and a shift, which takes a width-cast operand.
	var f3 uint32 = (0x7fffffff + 1) - 1
	var q uint16 = 0x7fffffff + 1 - 0x7fff0001
	var sh uint32 = 1 << 31
	fmt.Println(f3, q, sh)

	// The result still behaves as a uint64 at run time: wrapping arithmetic and
	// comparison against a value computed from a variable.
	one := uint64(1)
	fmt.Println(d == (0x7ffffffff+one), j+2, a.inVal<<28)
}
