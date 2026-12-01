package main

import (
	"fmt"
	"math"
)

func main() {
	var a int8 = 127
	a++
	fmt.Println(a)
	var b uint8 = 0
	b--
	fmt.Println(b)
	var c int16 = math.MaxInt16
	c += 2
	fmt.Println(c)
	var d int32 = math.MinInt32
	d = -d
	fmt.Println(d)
	var e int64 = math.MaxInt64
	e *= 2
	fmt.Println(e)
	var f uint32 = 1 << 31
	f *= 2
	fmt.Println(f)
	var g int = math.MinInt
	fmt.Println(-g, g-1)
	var h uint64 = 3
	h -= 5
	fmt.Println(h)
	var i int8 = -128
	fmt.Println(i * -1, i / -1)
	var j uint16 = 300
	j *= j
	fmt.Println(j)
}
