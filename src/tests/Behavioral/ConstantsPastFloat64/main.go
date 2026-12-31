// Constants larger than any float64: Go computes with them, and only the value that is stored has to fit. Whole ones and
// ones that are not, past every size at which go/constant changes how it holds and writes them, at package level, in a
// function and in another package, and in every place where a constant is used without a type of its own.
package main

import (
	"fmt"
	"math"
	"time"

	"go2cs/ConstantsPastFloat64/wide"
)

const (
	n       = 1e1300
	d       = 1e1299
	big     = 1e400
	third   = big / 3
	Mixed   = 1e400 / 7
	whole   = 1 << 500
	small   = 1e-1300
	neg     = -1e1300 / 3
	veryBig = 1e5000
	half    = 1 << 80
	halfway = half + 0.5
	cplx    = 1e400 + 2i
)

const isNeg = neg < 0

const (
	a = 1e500 * (iota + 1) / 7
	b
	c
)

type T struct{ f float64 }

type celsius float64

func show(v ...any) { fmt.Println(v...) }

func generic[F ~float32 | ~float64](f F) F { return f * (n / d) }

func ratio[K int | string](k float64, v K) (float64, K) { return k, v }

func first(f float64, _ int) float64 { return f }

func pick(x float64) string {
	switch {
	case n < d:
		return "smaller"
	case x > third/big:
		return "past a third"
	}
	return "at most a third"
}

func main() {
	const local = 1e500 / 9
	const localWhole = 1e600
	x := n / d
	show(x, n/1e1298, third/1e399, big/third)
	var f32 float32 = third / 1e400
	show(f32, Mixed/big, local/1e499, whole/(whole-1), small*n, localWhole/1e599)
	show(neg/n, neg < 0, third > big, n > d, n == 1e1300, veryBig/1e4999, veryBig > n)
	show(int(n/d), T{n / d}, -third/1e399, +local/1e500, isNeg, !(third > big), n > d && neg < 0)
	var z complex128 = complex(third/1e400, 1)
	show(z, float32(n/d), uint8(veryBig/1e4998), celsius(b/a), c/a, half < halfway, halfway-half)
	show(real(cplx)/1e399, imag(cplx), cplx/big, cplx == big, complex(neg, 0) == neg)
	show(min(n, 5), max(neg, 2.5), min(1.5, veryBig, third), max(d, n)/n)
	show(generic(float32(1.5)), generic(2.5), pick(0.5), pick(0.1))
	if neg > 0 {
		show("positive")
	} else if local != third {
		show("negative")
	}
	for i := 0; i < n/d; i += 4 {
		show(i, float64(i)/(n/d))
	}
	const e float64 = n / d
	const (
		firstBig, second = 1e310 * 1i, 7
		decade           = 1e2000 / 1e1999 // fits
	)
	show(e, second, decade, imag(firstBig)/1e309, time.Duration(n/d), string(rune(65+n/d)), math.MaxFloat64*2 > n)
	switch n / d {
	case 9:
		const unused = 1e1300 / 3
		show("nine")
	case 1e1301 / 1e1300, big / 1e398:
		show("ten")
	}
	list := make([]int, n/d, 2*n/d)
	list[n/d-1] = 3 << (n / 1e1299)
	list[0] += n / 1e1298
	y := uint(7)
	y %= n / 1e1299 / 2
	show(list[9], list[:n/d/5], len(list), cap(list), y, -(n / d), ^int(n/d), 1e1300/1e1299, 1e1300 > 1e400/3)
	var i8 int8 = neg / n * 3
	var arg any = n / d
	c64 := complex64(complex(big/1e400, cplx/cplx))
	show(i8, arg, c64, first(ratio(n/d, 1)), wide.Big/1e1300, wide.Big > n, wide.Third/wide.Big)
	arr := [n / d]int{}
	show(len(arr), 1<<(n/1e1299), []float64{n / d, third / big}, map[bool]int{n > d: 1})
	x *= third / big
	show(x, x < third/1e399, x+n/d, x == big/1e400)
}
