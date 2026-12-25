package main

import (
	"fmt"
	"math"
)

const Big = 1 << 100
const Huge = Big * Big

func main() {
	fmt.Println(Big >> 98)
	fmt.Println(Huge >> 199)
	const f = 1e300 * 1e300 / 1e300
	fmt.Println(f)
	const third = 1.0 / 3
	fmt.Println(third*3 == 1)
	x := 1.0 / 3
	fmt.Println(x*3 == 1)
	fmt.Println(math.MaxUint64/2, uint64(math.MaxUint64))
	const r = 'a' + 1
	fmt.Println(r, string(rune(r)))
	const s = "ab" + "c"
	fmt.Println(len(s), s[1])
	fmt.Println(7/2, 7/2.0, 7.0/2, -7/2)
	const k = 5 % 3
	fmt.Println(k, -5%3)
	fmt.Println(1<<62, -1<<63)
	var i8 int8 = 1 << 6
	fmt.Println(i8)
	const c = 10i * 10i
	fmt.Println(c, real(c))
}
