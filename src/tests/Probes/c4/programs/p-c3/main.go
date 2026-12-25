package main

import "fmt"

const big = 1 << 100

func i64(x int64) int64 { return x }

func main() {
	fmt.Println((1 << 100) >> 98)
	fmt.Println((1 << 64) >> 60)
	fmt.Println((1 << 64) / (1 << 60))
	fmt.Println((1<<64 - 1) >> 63)
	fmt.Println((1<<65 - 1) & 0xff)
	fmt.Println((1 << 64) % 1000)
	fmt.Println(1<<64>>32 - 1)
	x := (1 << 70) >> 65
	var y uint32 = 7
	var z uint64 = (1<<64)/10 + 1
	var f float64 = 1 << 64
	var g float64 = (1 << 80) / 3
	fmt.Println(x, y, z, f, g, i64((1<<64)>>4))
	fmt.Println(big>>98, (big-1)>>98, big/3>>90, (big>>50)>>48, 3*big/(1<<100))
	const c = (1 << 100) >> 98
	const m = (1<<64 - 1) / 3
	fmt.Println(c, uint64(m), m)
	n := 5
	fmt.Println(n+(1<<64)>>62, n > (1<<64)>>62, n*((1<<66)/(1<<64)))
	fmt.Println(10000000000*10000000000/10000000000, 1e19/1e18, 18446744073709551616/2/2)
}
