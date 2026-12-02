// An untyped constant shifted by a non-constant count takes its type from the context, and Go zeroes a left shift
// (and sign-extends a right shift) whose count reaches the type's width. Here the context is a NAMED integer type.
package main

import "fmt"

type I8 int8
type U8 uint8
type I16 int16
type I32 int32
type U32 uint32
type I64 int64
type U64 uint64

const bias = 1023
const one = 1

func negative(n int) (r U32, msg string) {
	defer func() {
		if e := recover(); e != nil {
			msg = fmt.Sprint(e)
		}
	}()
	r = 1 << n
	return r, "no panic"
}

func main() {
	s1, s3, s7, s9 := uint(1), uint(3), uint(7), uint(9)
	s31, s33, s40, s63, s65 := uint(31), uint(33), uint(40), uint(63), uint(65)

	// A literal left operand: in range, at the width, past it.
	var a U32 = 1 << s31
	var b U32 = 1 << s33
	var c I64 = 1 << s63
	var d I64 = 1 << s65
	fmt.Println("literal:", a, b, c, d)

	// 8- and 16-bit named types: a count past 31 too.
	var e U8 = 1 << s7
	var f U8 = 1 << s9
	var g U8 = 1 << s33
	var h I16 = 3 << s3
	var i I16 = 1 << s40
	fmt.Println("narrow:", e, f, g, h, i)

	// Right shifts: an unsigned operand zeroes, a signed one keeps its sign.
	var j U32 = 0x80000000 >> s33
	var k I32 = -1024 >> s33
	var l I32 = -1024 >> s1
	fmt.Println("right:", j, k, l)

	// An untyped named constant, and a computed constant over untyped named constants.
	var m U64 = one << s65
	var n U32 = (bias + 1) << s1
	var o U32 = (bias + 1) << s33
	var p I64 = (bias + 1) << s63
	fmt.Println("constant:", m, n, o, p)

	// A named untyped constant under a sign or a complement: the named route owns it as it does a computed constant,
	// apart from the predeclared contexts' bare-constant retype.
	var t I32 = -bias << s1
	var u I32 = ^bias << s33
	var w U32 = +bias << s33
	var x I64 = -bias >> s65
	var y U64 = +one << s63
	fmt.Println("signed:", t, u, w, x, y)

	// A narrow signed named type: the guard runs at int8 and re-narrows, -128 at the width less one and 0 past it.
	var z8 I8 = 1 << s7
	var z9 I8 = 1 << s9
	fmt.Println("narrow signed:", z8, z9)

	// The context's named type from the other operand.
	var q U32 = 2
	fmt.Println("expression:", q+1<<s33, q|1<<s9, q&(1<<s33) == 0)

	// A negative count panics.
	r, msg := negative(-1)
	fmt.Println("negative:", r, msg)
}
