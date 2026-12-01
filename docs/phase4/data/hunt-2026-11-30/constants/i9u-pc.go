package main

import "fmt"

const a = 1 << 40

const b = 1 << 41

const low = 0x95

const m = 0xc6a4a7935bd1e995

func add[T ~int64 | ~float64](x T) T { return x + (a|b)>>40 }

func flag[T ~int64 | ~float64](x T) T { return x + (a|low)&0xff }

func main() {
	fmt.Println(a|1 > 5, a|b > b, a&^1 == a, a^b > b, (a|1)%1000 == 777, a&b == 0)
	fmt.Println(low|1 > 5, low&0xf == 5, low^1 == 0x94)
	fmt.Println(add[int64](0), add[float64](0.5), flag[int64](0), flag[float64](0.5))
	var u uint64 = m | 1
	var w uint64 = a | b
	var k = a | b
	x := uint64(3)
	fmt.Println(u, w, k, x&m, x|a, x&^a, x^(a|b))
	if a|b == 3<<40 {
		fmt.Println("flags equal")
	}
	switch {
	case a|b > b:
		fmt.Println("above")
	default:
		fmt.Println("not above")
	}
}
