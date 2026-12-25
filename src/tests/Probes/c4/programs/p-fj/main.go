package main

import "fmt"

func to[T ~int | ~uint32 | ~uint64](f float64) T { return T(f) }

func main() {
	f := -1.0
	fmt.Println(uint32(f), to[uint32](f), uint64(f), to[uint64](f))
}
