package main

import "fmt"

const m = 0xc6a4a7935bd1e995

const half = 1 << 62

const bias = 1023

const top = 1 << 63

func scale[T ~int64 | ~float64](x T) T { return x + (m|1)%1000 }

func mask[T ~int64 | ~float64](x T) T { return x + (m&^0xff)>>56 }

func xor[T ~int64 | ~float64](x T) T { return x + (m^top)>>62 }

//go:noinline
func counts(s int, x int64, u uint64) {
	fmt.Println(x < (bias+1)<<s, u < (bias+1)<<s, (bias+1)<<s < 0, (bias+1)<<s > 0)
	fmt.Println(u+(bias+1)<<(s+11), x+(bias+1)>>(s+11), (bias+1)<<(s+11) == 0, (bias+1)>>(s+11) == 0)
	var i interface{} = (bias + 1) << s
	switch v := i.(type) {
	case int:
		fmt.Println("int", v)
	default:
		fmt.Printf("other %T\n", v)
	}
	fmt.Printf("%d %T\n", (bias+1)<<s, (bias+1)<<s)
}

func main() {
	fmt.Println(m&0xff == 0x95, m|1 > half, m^1 > 0, m&^1 > 0, m|top == m, m&top > 0)
	fmt.Println((m|1)%1000 == 493, (m|1)>>62 == 3, (m^top)>>62 == 1, (half|top)/3 > half)
	fmt.Println(scale[int64](0), mask[int64](0), xor[int64](0))
	fmt.Println(scale[float64](0.5), mask[float64](0.5), xor[float64](0.5))
	counts(1, 5, 7)
	counts(53, 5, 7)
}
