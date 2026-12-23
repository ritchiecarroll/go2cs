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

type small uint8

// Arithmetic around a shift by a named constant is a constant in Go. The C# shift
// is an int computed at run time, which converts to none of the types below by
// itself: the whole takes its slot's type (andybalholm/brotli's context map).
const (
	maskBits = 9
	unit     = 1
)

var (
	packageMask uint32  = (1 << maskBits) - 1
	bareMask    uint32  = 1<<maskBits - 1
	namedMask   mode    = 1<<maskBits - 1
	narrowMask  uint8   = 1<<(maskBits-5) - 1
	negative    int8    = -(1 << (maskBits - 3)) + 1
	nativeMask  uint    = 3 * (1<<maskBits - 1) / 2
	addressMask uintptr = 1<<maskBits - 1
	widest      uint32  = 1<<(maskBits+23) - 1
	wideMask    uint64  = 1<<(maskBits+22) - unit
	shifted     uint32  = (1<<maskBits - 1) << 2
	table               = map[small]uint16{1<<(maskBits-6) - 1: 1<<maskBits + maskBits}
)

func masks(x uint32, y uint64, z mode, b small, n uint) (uint32, uint64, mode, small, uint32, uint32, bool) {
	var s uint32 = (1<<maskBits - 1) << n

	return x & (1<<maskBits - 1), y &^ (1<<maskBits - 1), z & (1<<maskBits - 1), b | (1<<(maskBits-6) - 1),
		s, (1<<maskBits - 1) * x, x > 1<<maskBits-1
}

func constantMasks() {
	var local uint32 = (1 << maskBits) - 1
	local += 1<<maskBits - 1
	c := make(chan small, 1<<(maskBits-6)-1)
	c <- 1<<(maskBits-6) - 1
	fmt.Println(packageMask, bareMask, namedMask, narrowMask, negative, nativeMask, addressMask, widest, wideMask, shifted, table)
	fmt.Println(masks(0xFFFFFFFF, 1<<40, 0xFFFF, 0x80, 2))
	fmt.Println(take32(1<<maskBits-1), []uint32{1<<maskBits - 1}, []mode{1<<maskBits - 1}, varint{inVal: 1<<maskBits - 1}, local, <-c, cap(c))
	fmt.Printf("%T %T %v\n", uint32(1<<maskBits-1), mode(1<<maskBits-1), 1<<maskBits-1)
}

// The value of such arithmetic can leave int32 where each shift is inside it. C#'s
// int wraps there, and a cast of the wrapped int to 64 bits extends its sign:
// `1<<b30 * 3` was 18446744072635809792 in a uint64. A step past int64 and a shift
// to the right by 32 or more have no int form either.
const (
	b3  = 3
	b30 = 30
	b31 = 31
	b32 = 32
	b33 = 33
	b62 = 62
	b63 = 63
)

type wide uint64

type address uintptr

type native uint

func returned() mode { return 1<<b30 ^ 0x55 }

func constantsPastInt32(n uint, p uintptr, a address, w wide) {
	var u64 uint64 = 1 << b30 * 3
	var u uint = 1 << b30 * 3
	var up uintptr = 1 << b30 * 3
	var u32 uint32 = 1 << b30 * 3
	var ad address = ((2 + 1<<b30) * 2) >> n
	var wd wide = (1<<b3 - 1) << b30
	var nt native = 1<<b30*2 + 1<<b30
	fmt.Println(u64, u, up, u32, ad, wd, nt, (1<<b30*3)^p, (1<<b30*3)|w, a+(1<<b3-1), a^(1<<b30*3))

	var e31 uint64 = 1<<b31 + 1
	var e32 uint = 1<<b32 - 1
	var e33 uintptr = 1<<b33 - 1<<b31
	var e62 uint64 = 1<<b62*3 + 1
	var e63 wide = 1<<b63 - 1
	var top uint32 = 1 << b63 >> b32
	fmt.Println(e31, e32, e33, e62, e63, top, uint64(1<<b30+1<<b30), []uint64{1 << b30 * 2, 1<<b63 + 1<<b62})

	flags := [4]address{1: 1<<b3 | 1<<b30, 2: 1<<b33 | 1<<b3}
	flags[3] = 1<<b32 ^ 1<<b3
	var small small = 1 << b30 >> 28
	var mixed uint64 = (1<<b30 + 1<<b3) | 1<<b3
	fmt.Println(flags, returned(), small, mixed, wide(1<<b63|1<<b3), native(1<<b30&^2))

	var f float64 = ^(1 << b63)
	var g float64 = 1 << b30 * 3
	var gone int = 1 << b30 >> b32
	var signed int64 = 1 << b63 >> b62
	fmt.Println(f, g, gone, signed, (1<<b30>>b33)+int(n))
}

func main() {
	constantMasks()
	constantsPastInt32(1, 5, 9, 4)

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
