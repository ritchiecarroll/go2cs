package main

import "fmt"

const m = 0xc6a4a7935bd1e995
const hi = m >> 32

func shr[T ~uint64 | ~float64](x T) T { return x * (m >> 62) }
func quo[T ~uint64 | ~float64](x T) T { return x + m/3 }

func main() {
	a := m >> 60
	var b uint64 = m / 3
	c := m % 1000
	var d uint32 = m >> 40
	e := uint64(m) >> 60
	var f float64 = m >> 1
	h := uint64(7)
	h ^= m >> 33
	g := []uint64{m >> 1, m / 5}
	i := m>>60 + 1
	fmt.Println(a, b, c, d, e, f, h, g, i, hi)
	fmt.Println(shr[uint64](3), shr[float64](3), quo[uint64](1), quo[float64](1))
	fmt.Println(m>>60 == 12, m/3 > 1<<62, uint64(m%7))
}
