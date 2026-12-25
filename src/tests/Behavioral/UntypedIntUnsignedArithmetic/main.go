// Regression test: a named untyped integer constant above MaxInt64 is an exact integer in Go. golib's UntypedInt holds
// it as its uint64 bit pattern with an unsigned flag, and its comparisons read that value, but its arithmetic read the
// signed payload: where the converter leaves such an expression to run (a type-parameter operand whose value fits
// int32, a constant comparison), `m >> 62` was -1 where Go has 3, `m % 1000` -123 where Go has 493, and `m-1 > 0`
// false. A sum, product or left shift past MaxInt64 wrapped negative the same way.
package main

import "fmt"

const m = 0xc6a4a7935bd1e995

const half = 1 << 62

// A computed constant shifted by a VARIABLE count is not a constant: Go shifts it at the type of its context (int
// unless the context says otherwise) and wraps there, so it reads differently against an int and a uint64.
const bias = 1023

func mulShift[T ~int64 | ~float64](x T) T { return x * (m >> 62) }

func addMod[T ~int64 | ~float64](x T) T { return x + m%1000 }

func addDiv[T ~int64 | ~float64](x T) T { return x + m/(1<<62) }

// &, | and &^ over a constant past MaxInt64 keep all 64 bits.
const top = 0xff00000000000000

func addOrMod[T ~int64 | ~float64](x T) T { return x + (m|1)%1000 }

func addAndNot[T ~int64 | ~float64](x T) T { return x + (m&^0xff)>>56 }

func main() {
	fmt.Println(mulShift[int64](1), addMod[int64](0), addDiv[int64](0))
	fmt.Println(mulShift[float64](2), addMod[float64](0.5), addDiv[float64](1))
	fmt.Println(m>>60 == 12, m%2 == 1, m-1 > 0)
	fmt.Println(half+half > half, half*2 > half, half<<1 > half, -(half+half) < 0)
	// near misses: the same constants folded where they are typed
	var u uint64 = m >> 33
	var h uint64 = half + half
	fmt.Println(u, h)

	s := 53
	var x int64 = 5
	var w uint64 = 7
	fmt.Println((bias+1)<<s < 0, x < (bias+1)<<s, w < (bias+1)<<s, (bias+1)<<(s+11), (bias+1)<<(s&31))
	var i interface{} = (bias + 1) << s
	_, isInt := i.(int)
	fmt.Println(isInt)
	// an operand Go binds as tightly as the shift, with no parentheses of its own, and a bounded count
	var j interface{} = 2 * bias << (s & 63)
	_, isInt = j.(int)
	fmt.Println(2*bias<<(s&63) < 0, 2*bias<<(s&63), isInt)
	// literals alone shifted by a variable count, a conversion of a named constant by a count past the width, and a
	// unary plus over a constant past int32
	wide := 70
	const bigc = 1 << 40
	plus := +bigc
	fmt.Println((4-1)<<s, (1<<4-1)<<(s&63), uint64(bias)<<wide, plus)
	// a named constant under a sign, shifted past int64
	t := 54
	var k interface{} = -bias << t
	_, isInt = k.(int)
	fmt.Println(+bias<<t, +bias<<t < 0, -bias<<t, isInt)

	fmt.Println(m|1 > half, m&top > 0, (m|1)%1000 == 493, addOrMod[int64](0), addAndNot[int64](0))

	bitConstants()
}
