package main

import "fmt"

// Go evaluates a constant expression in ARBITRARY PRECISION and requires only the FINAL value to
// be representable in the target type -- a SUBexpression is free to overflow it. `[]int32{1<<31 - 1}`
// is legal Go: the inner shift is 2147483648 (past int32), the difference 2147483647 is not.
//
// The converter folds such an out-of-int32-range subexpression to a C# `long` literal (C# would
// otherwise compute the operators in int32 and overflow at compile time), which widens the WHOLE
// element rendering to `long`. `long` converts implicitly to none of the narrower integer targets,
// so the emission must narrow back to the target type exactly once -- otherwise the element fails
// to compile (CS0266 at a composite element or assignment, CS1503 at an argument). This test pins
// both the values and the shapes that must NOT change: a subexpression that stays inside int32
// keeps its readable operator form, and a whole value already past int32 folds outright.
func main() {
	// int32 elements: two controls whose subexpressions stay in range, then the overflowing ones.
	i32 := []int32{0, 1, 1 << 20, 1<<20 + 1, 1<<31 - 2, 1<<31 - 1}

	// int64 elements: `long` IS the widened width, so these need no narrowing at all.
	i64 := []int64{1 << 60, 1<<62 + 1, 1<<63 - 1}

	// Narrower / unsigned / native-width targets all take the same narrowing.
	i16 := []int16{1<<15 - 1}
	u32 := []uint32{1<<32 - 1}
	u64 := []uint64{1<<40 + 1, 1<<64 - 1}
	ptr := []uintptr{1<<40 + 1}
	ints := []int{1<<31 - 1}

	// The same shape away from a composite literal: a typed assignment, an explicit conversion
	// (which must not double the cast), and a function argument.
	var n32 int32 = 1<<31 - 1
	c32 := int32(1<<31 - 1)
	var nptr uintptr = 1<<40 + 1

	for _, v := range i32 {
		fmt.Println(v)
	}

	for _, v := range i64 {
		fmt.Println(v)
	}

	for _, v := range i16 {
		fmt.Println(v)
	}

	for _, v := range u32 {
		fmt.Println(v)
	}

	for _, v := range u64 {
		fmt.Println(v)
	}

	for _, v := range ptr {
		fmt.Println(v)
	}

	for _, v := range ints {
		fmt.Println(v)
	}

	fmt.Println(n32, c32, nptr)
	showInt32(1<<31 - 2)
	showUint32(1<<32 - 1)

	// A subexpression past INT64 ENTIRELY under a NATIVE-WIDTH target. `1 << 63` is
	// 9223372036854775808, so no signed `long` fold can carry it, and `nuint` has no implicit
	// conversion from `ulong` -- the emission must widen past int64 AND narrow to the target in
	// one step. Without it C# computes the element in int32 (CS0029 `int` -> the target, and
	// CS0019 when a named-const operand has already forced the other side wide). math/big's
	// `nat{..., 1 + 1<<(_W-1), _M ^ (1 << (_W - 1))}` (int_test.go TestQuoStepD6) is exactly this
	// shape, where Word is a NAMED type over uintptr -- covered here alongside the plain targets.
	words := []Word{1 + 1<<(_W-1), _M ^ (1 << (_W - 1))}
	wide := []uintptr{1 + 1<<63, _M ^ (1 << (_W - 1))}
	uns := []uint{1 + 1<<63}

	// uint64 already folded this shape (bare `UL`, no cast); pinned so that emission stays put.
	u64wide := []uint64{1 + 1<<63}

	for _, v := range words {
		fmt.Println(v)
	}

	for _, v := range wide {
		fmt.Println(v)
	}

	for _, v := range uns {
		fmt.Println(v)
	}

	for _, v := range u64wide {
		fmt.Println(v)
	}

	// UNARY roots. go/types types only the ROOT of a constant operator expression and leaves its
	// operands untyped, so a NEGATED widened constant has no typed binary anywhere to hang the
	// narrowing cast on -- it can only be placed at the unary root. strconv's atoi_test parseInt32
	// table (`{"-2147483647", -(1<<31 - 1), nil}`) emitted a bare `-(2147483648L - 1)` against an
	// int32 struct field (CS1503). `^` takes the same treatment, and an `int` target narrows to nint.
	negs := []int32{-(1<<31 - 1), -(1<<31 - 2), ^(1<<31 - 1)}
	negInts := []int{-(1<<31 - 1)}

	// Control: the int16 shift folds nothing (32767 is inside int32), so this element's cast comes
	// from the composite path's own narrowing, not from the widened-fold rule -- shape must not move.
	neg16 := []int16{-(1<<15 - 1)}

	// The fold need not be a DIRECT operand -- the operator form is emitted over the operand
	// RENDERINGS, so a subtree that does not fold itself still renders `long` when one of ITS
	// operands does. Here the root's operands are `(1<<31 - 1)` / `1<<40>>20` (both in range, both
	// unfolded) and `1`; only the nested shift folds. Exactly ONE cast may appear: go/types leaves
	// an interior node untyped, so it never carries a narrowing cast of its own.
	deep := []int32{(1<<31 - 1) - 1}
	deeper := []int32{1<<40>>20 - 1}

	// The same shapes away from a composite literal: a typed assignment, an explicit conversion
	// (which must not double the cast), a struct field (the atoi_test table shape), and an argument.
	var negAssign int32 = -(1<<31 - 1)
	negConv := int32(-(1<<31 - 1))
	rows := []row{{"-2147483647", -(1<<31 - 1)}}

	for _, v := range negs {
		fmt.Println(v)
	}

	for _, v := range negInts {
		fmt.Println(v)
	}

	for _, v := range neg16 {
		fmt.Println(v)
	}

	for _, v := range deep {
		fmt.Println(v)
	}

	for _, v := range deeper {
		fmt.Println(v)
	}

	fmt.Println(negAssign, negConv, rows)
	showInt32(-(1<<31 - 1))
	showInt32((1<<31 - 1) - 2)
	shiftedSteps(4026531840, 4026531840, 4026531840, 549755813888, 7516192768)
	literalsPastInt32(1, 0xF000000F, 0xF000000F, 5, 9)
	constSteps(7, 7, 7, 7)
	fmt.Println(narrowSteps(0x7f))
	countsWithAType(1.5, 9, 9, 9)
	stepsOutOfReach(2, 0.5, 3i, 7)
	wholeFloats(100, 8000)
	fmt.Println(narrowWithNames(1))
}

// A SHIFT of a step, `4096*15<<16`: C# computes it in int32 and drops the high bits with no error, so a uint32 equal to
// the constant compared unequal to it, and a uint took another value.
func shiftedSteps(x uint32, u uint, w uint64, p uintptr, f float64) {
	fmt.Println(x == 4096*15<<16, x < 4096*15<<16, x >= 3*1024<<20, u == 4096*15<<16, w == 4096*15<<16)
	fmt.Println(x&(4096*15<<16), x-3*1024<<20, w+(255<<13)<<18, p == (8<<10)<<26, f == 7%0xff<<30)

	switch x {
	case 4096 * 15 << 16:
		fmt.Println("the constant")
	default:
		fmt.Println("another")
	}

	x -= 4096 * 8 << 16
	showUint32(x)
	showUint32(4096 * 15 << 16)
	fmt.Println(func() (string, uint32) { return "returned", 1024 * 3 << 20 }())
	fmt.Println(map[uint32]uint64{4096 * 15 << 16: 0x7fffffff * (8 << 9)}, uint(4096<<18)<<7, []uint{(4096 << 18) << 7})

	// A RIGHT shift by 32 or more, which C# masks to five bits, and by 64 or more for a long.
	fmt.Println(65536<<7>>38, u>>(3*5>>33), uint64(w)+(65536<<7)>>38, p+(1<<40>>65), []uint8{100 * 2 >> 33}, f+(4096*3)>>33)

	// Controls: a literal shifted by itself, a step within int32, and a step beside a long.
	fmt.Println(x == 1<<31-1, []uint32{3 << 30, 1024 * 3 << 4}, w > 1<<40, w&(1<<40-1), 1<<40>>38)
}

// lowBits is a named constant beside a literal past int32.
const lowBits = 0x0F

type mode uint32

// A LITERAL from 1<<31 to 1<<32-1 inside a constant expression takes the unsigned type of the whole expression: written as an
// `nint`, it met a `ulong` on the other side of `|` and `==`.
func literalsPastInt32(x uint32, u uint, w uint64, p uintptr, i int64) {
	showUint64(0xF0000000 | lowBits)
	showUint64(0xF0000000 % 1000)
	fmt.Println(w == 0xF0000000|lowBits, w == 0xF0000000/16, w&(0xF0000000>>4), 0x80000000<<4|lowBits == w)
	fmt.Println(u == 0xF0000000|lowBits, x == 0xF0000000^lowBits, mode(x) == 0xF0000000&0xffff0000, p == 0xF0000000|lowBits)
	fmt.Println([]uint64{0xF0000000 | 1, 0xF0000000 &^ lowBits, 1<<32 | 0x80000000, lowBits | 0x80000000<<4}, []uint32{0xF0000000 | 1, 0xF0000000 % 7})

	// Controls: a signed type keeps its own literal.
	fmt.Println(i == 0xF0000000|lowBits, i|(0xF0000000|1), 0xF0000000%1000)

	switch x {
	case 0xF0000000 / 16:
		fmt.Println("a quotient")
	case 7 % 0x80000000 / 7:
		fmt.Println("one")
	}

	w = 0xF0000000 / 7
	showUint64(w)
}

// far is a named constant that no 32-bit type holds.
const far = 1<<40 + 4

type small uint8

type index int32

// constSteps holds constants whose value fits the type while a step of theirs does not, or meets the type in C# as another one.
func constSteps(x uint32, s int32, b uint8, w uint64) {
	// A literal past int32 in a signed type of 32 bits.
	showInt32(100/0x80000000 + 7)
	fmt.Println(s|0x80000000%3<<13, []int32{15 % (0x80000000 / 65535)}, index(s)*(0x80000000-0x7fffffff-1+9))

	// A step below zero beside such a literal in an unsigned type.
	showUint32((5 - 0x80000003) + 0x80000004)
	showUint64((5 - 0x80000003) + 0x80000004)
	fmt.Println(b*((5-0x80000003)+0x80000004), uint(w)*(-5&7))

	// A shift by the width of the type or more, of what is computed.
	fmt.Println(b+(4096&^1024)>>9, small(b)+(lowBits|1024)>>9, mode(x)+(lowBits+1)>>36, s+(1024^1024)<<36)

	// A shift by 32 or more beside another step.
	showUint64((31 >> 36) << 5)
	fmt.Println(w == 7-(31>>36), x+((8>>41)*0x400), mode(x)*(31>>36|3))

	// A bitwise step on a number that the type does not hold.
	fmt.Println(x*((far-1)&7), b*((far-1)&7), index(s)*((far-1)&7), w+lowBits&^(far-1))

	// Controls: each keeps its operators.
	fmt.Println(x*(lowBits>>2), b*(lowBits&3), s*(1024>>3|1), x*(far&7), w+far>>9)
}

type level uint8

const top level = 5

// narrowSteps reads arithmetic in an 8- or 16-bit type on what is no constant to C#: a shift by the type's width or more, a value
// of a type of the program's own, a call.
func narrowSteps(x int16) (uint8, error) {
	const typed int16 = 300
	var a int16 = (int16(7) >> 30) - int16(3)
	var b int8 = -(int8(7) >> 9) * 2
	c := []uint16{(uint16(9)>>16 + 3) % 2, uint16(9)>>16 | 4}
	a += (typed >> 16) + 2
	x &^= (typed >> 16) + 1
	fmt.Println(a, b, c, x, x+((typed>>16)+2), ^(int8(3) >> 8))
	var d, e uint8 = uint8(top) + 1, uint8(level(127)) >> 3
	var f int8 = int8(len("abc")) - 9
	d += uint8(top) * 2
	g := []int16{int16(top) - 9, int16(min(uint8(top), uint8(1))) * 3}
	fmt.Println(d, e, f, g, uint8(top)+11 == d)
	return (uint8(200)>>9 + 1) * 2, nil
}

const bits level = 40
const wideBits uint = 40
const ptrBits uintptr = 3

type size uint64

// countsWithAType shifts a literal by a constant count that has a type. C# computed the shift in 32 bits as a float, which nothing
// reported, and where the count is no constant to C# (one of a type of the program's own, or a uintptr) its `int` met no other type.
func countsWithAType(f float64, b uint8, x uint32, w uint64) {
	var a float64 = 1 << bits
	f += 1<<wideBits - 1
	fmt.Println(a, f, f < 1<<bits, []float32{1 << wideBits}, float64(3<<uint8(40)), complex128(1<<bits))

	var c, d uint32 = 3 + 1<<top, 1 - 1<<top + 40
	x |= 1<<top | 1<<ptrBits
	b -= 1<<ptrBits - 1
	fmt.Println(c, d, x, b, w == 1<<ptrBits+1, size(w)*(1<<top-1), []uint16{2*3<<top + 1}, min(w, 1<<ptrBits+4))

	// A count with a complement in it, which C# computes when the program runs.
	var e uint8 = uint8(128) >> uint(^int(-3))
	fmt.Println(e, []uint8{uint8(200) >> (int(7) &^ 5), 3 + 1<<(uint(7)&^4)})

	// Controls: a count without a type, and types that take C#'s `int`.
	fmt.Println(1<<top|1, int64(7+1<<5), x+3+1<<5)
}

const page = 4e3
const wide = 1 << 63
const two = 2
const third int8 = 3

// odd is a whole number that no float64 holds.
const odd = 1<<62 + 3.0

type address uintptr

type ratio float64

// stepsOutOfReach has constants with a step that no 64-bit type holds, or that is a whole number only in Go. C# computed the step
// in 32 or 64 bits, or as a float, and nothing reported it.
func stepsOutOfReach(f float64, r ratio, z complex64, u uint32) {
	fmt.Println(f+far<<40, f*(two+1<<64), f/(two-1<<64), r+(far<<30-0.5), z+(far<<40), float32(-far<<30))
	r -= 3.0 << 31
	f -= max(two, 100) << 64
	fmt.Println(r, f, ratio(^(255 + wide)), r+^(1<<64-1), max(two, 1<<32), max(two, min(1<<33, far)))
	fmt.Println(u+two/(1<<63)*3, complex64(1<<64-1), complex(two/(1<<64-1), far<<40), real((1<<62)*page), z-complex64(page*0.1*0.1))
	fmt.Println(int64(u)+odd, int64(u)-(-odd), u<<(('a'<<(two&31))>>41), max(1.5, 1<<32)*f)
	fmt.Println(f+1<<(two&7), f+7&^two, r*(two^6), (far<<30)>>40)
}

// wholeFloats uses a constant that is written as a float where an address stands.
func wholeFloats(a address, p uintptr) {
	fmt.Println(a+page, p-page, page*a, p/page, a&^page, p < page, a == page, a+(page+64), p-page*2)
	a += page
	p -= page
	var q uintptr = page
	fmt.Println(a, p, q, []address{page, two}, map[address]uintptr{page: page})
}

type cell struct {
	a int8
	c uint16
}

// narrowWithNames computes constants of a small type with one that has no type, which C# computes as an int.
func narrowWithNames(n int8) int8 {
	all := map[string]int8{"a": third * two, "b": two - third}
	all["c"] = third + two
	c := make(chan int8, 1)
	c <- third * two
	var v int8 = two * third
	fmt.Println(all, <-c, v, []cell{{third * two, two}}, map[int8]cell{third * two: {a: two * third}}, []map[string]int8{{"d": third * two}})
	variadic(third*two, third+two)
	return third * two
}

func variadic(values ...int8) {
	fmt.Println(values)
}

func showUint64(v uint64) {
	fmt.Println(v)
}

// row mirrors strconv's atoi_test parseInt32 table entry -- a struct whose int32 field is
// initialized from a negated widened constant.
type row struct {
	in  string
	out int32
}

// Word mirrors math/big's Word -- a NAMED type whose underlying type is uintptr, so its elements
// take the native-width fold through a [GoType] wrapper rather than a primitive target.
type Word uintptr

const (
	_W = 64
	_B = 1 << _W
	_M = _B - 1
)

func showInt32(v int32) {
	fmt.Println(v)
}

func showUint32(v uint32) {
	fmt.Println(v)
}
