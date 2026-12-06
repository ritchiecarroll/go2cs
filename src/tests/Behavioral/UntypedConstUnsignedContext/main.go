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

	// The result still behaves as a uint64 at run time: wrapping arithmetic and
	// comparison against a value computed from a variable.
	one := uint64(1)
	fmt.Println(d == (0x7ffffffff+one), j+2, a.inVal<<28)
}
