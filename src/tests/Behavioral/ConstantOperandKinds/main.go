// Constants whose operands C# holds in different kinds: a big constant beside an int, a mask past int64, complex shift
// counts, a local constant named iota, and a complex value converted to a type parameter.
package main

import (
	"fmt"
	"math"
)

const (
	huge  = 1 << 100
	one   = 1
	minus = -1
	small = 1<<8 - 1
	big   = 1<<63 - 1
	all   = math.MaxUint
)

func ok(b bool) bool { return b }

func hugeOperands() {
	fmt.Println(ok(huge+minus+1 == huge), ok(one+huge > huge), ok(huge-one < huge), ok(huge+minus*2 != huge))
	fmt.Println((huge+one)>>99, (huge-minus)&1, huge/(huge-one), huge%(one+6), (one+huge)>>98|one)
	const h = huge*small + one
	fmt.Println(ok(h > huge), h>>100, h%255)
}

func masks() {
	var i8, i16, i32, i64 int64 = 1, 2, 3, 4
	fmt.Println(i8 == small&(1<<64-1), i16 == (small&0xffff_ffff_ffff_ffff), i32, i64)
	fmt.Println(int64(small&0xffffffffffffffff), int64(big&0xffffffffffffffff), uint64(all&0xffffffffffffffff))
	var u uint64 = small & 0xffffffffffffffff
	var s int64 = big&0xffffffffffffffff - 1
	fmt.Println(u, s, int8(small&0xffffffffffffffff-1<<8))
}

func shifts() {
	x := 3
	fmt.Println(x<<1., x<<(1+0i), x<<0i, x>>(1.+0i), x<<(2-1i*0))
	fmt.Println(x<<(1<<x), x<<(1.<<x), x<<((1+0i)<<x), x<<(0i<<x))
	fmt.Println(x<<(all+0), x<<(all+0.), x<<(all+0.+0i), x>>(all+0i), -x>>(all+0i))
	var u8 uint8 = 200
	fmt.Println(u8<<(1+0i), u8>>(3+0i), u8<<(all+0i))
	x <<= 2 + 0i
	fmt.Println(x)
}

func iotaNames() {
	const (
		a    = iota
		iota = iota
		b
		c
	)
	const (
		d = iota + 5
		e
	)
	fmt.Println(a, b, c, d, e, iota)
}

func shadowed() {
	const one = one + 1
	const (
		big   = big - one
		small = small + big>>62
	)
	fmt.Println(one, big, small)
}

type cnum interface{ ~complex64 | ~complex128 }

type wave complex64

func toC[T cnum](re, im float64, c complex64) (T, T, T) {
	return T(complex(re, im)), T(c), T(complex(float32(re), 1)) * T(c)
}

func complexParams() {
	fmt.Println(toC[complex128](0.1, 2, 0.1+3i))
	fmt.Println(toC[complex64](0.1, 2, 0.1+3i))
	fmt.Println(toC[wave](0.1, 2, 0.1+3i))
}

func manyDeferred() {
	defer println(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 1<<40, "end", 1.5, true)
	fmt.Println("body")
}

func main() {
	hugeOperands()
	masks()
	shifts()
	iotaNames()
	shadowed()
	complexParams()
	manyDeferred()
}
