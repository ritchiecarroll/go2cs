package main

import "fmt"

const m = 0xc6a4a7935bd1e995

func rem[T ~uint64 | ~float64](x T) T { return x + m%1000 }
func div[T ~uint64 | ~float64](x T) T { return x + m/(1<<62) }
func sub[T ~uint64 | ~float64](x T) T { return x + (m - m + 5) }

func main() {
	fmt.Println(m-1 > 0, m>>1 > 0, m/2 > 0, m%2 == 1, m>>60 == 12, m>>62 != 3)
	n := 10
	if n < m>>60 {
		fmt.Println("less")
	}
	switch {
	case m>>61 == 6:
		fmt.Println("six")
	default:
		fmt.Println("other")
	}
	fmt.Println(rem[uint64](1), rem[float64](1), div[uint64](1), div[float64](1), sub[uint64](1))
}
