package main

import (
	"fmt"
	"math"
	"strconv"
)

func main() {
	var u uint64 = math.MaxUint64
	fmt.Println(u, int64(u), u/3, u%10)
	fmt.Printf("%d %x %o %b\n", u, u, u, uint8(u))
	fmt.Println(strconv.FormatUint(u, 36), strconv.FormatInt(math.MinInt64, 2))
	var i int64 = math.MinInt64
	fmt.Println(i, -i, i/10, i%10)
	fmt.Printf("%d %x %X %+d\n", i, i, i, i)
	m32, z := uint32(math.MaxUint32), uint(0)
	fmt.Println(m32+1, z-1)
	var up uintptr = 0
	up--
	fmt.Println(up == math.MaxUint64)
}
