package main

import "fmt"

func main() {
	var sum uint64 = 4000000000 + 4000000000
	var min int64 = -(1 << 63)
	fmt.Println(sum, min, 1.0<<3)
}
