package main

import "fmt"

const Max = 1<<64 - 1
const Big = 1 << 70

func main() {
	v, u := 3, uint8(200)
	fmt.Println(v<<(Max&7), u>>(Max&15), v<<(Big>>68), u>>(Big>>69))
	fmt.Println(v << (Max % 5))
	v <<= Max & 3
	u >>= Max & 1
	fmt.Println(v, u, 1<<(Max&7), uint16(1)<<(Big>>68))
}
