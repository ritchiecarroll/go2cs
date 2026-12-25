package main

import "fmt"

func f(reps, p uint32) (uint32, uint32) {
	if reps < 2<<p {
		var e uint32 = reps - (1 << p)
		return p + (e << 9), e
	}
	var e uint32 = (1 << p) - 1
	reps -= (2 << p) - 1
	return p + (e << 9), reps
}

func main() {
	fmt.Println(f(5, 2))
	fmt.Println(f(50, 2))
	fmt.Println(f(4000000000, 31))
	fmt.Println(f(1, 32))
}
