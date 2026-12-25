package main

import "fmt"

const big = 4294967295 * 4294967297

func main() {
	fmt.Println(-(1 << 63), uint64(big), uint64(65536*65536*65535+7))
	var u uint64 = 4000000000 * 4000000000
	fmt.Println(u)
}
