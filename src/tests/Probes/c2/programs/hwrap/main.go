package main

import "fmt"

type H uint32

func main() {
	h := H(4000000000)
	k := h + (1<<31 - 1)
	fmt.Println(k, k > h)
	fmt.Println(uint64(h + (1<<31 - 1)))
	var u uint32 = 4000000000
	fmt.Println(u + (1<<31 - 1))
}
