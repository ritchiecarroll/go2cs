package main

import "fmt"

const big = 1 << 70

func main() {
	x := uint64(1)
	fmt.Println(x << (big & 63))
	fmt.Println(x << (big >> 65 & 63))
	n := 5
	fmt.Println(n << ((1<<100 - 1) & 7))
	fmt.Println(n >> (big >> 70))
	n <<= (1<<80 - 1) & 3
	fmt.Println(n)
}
