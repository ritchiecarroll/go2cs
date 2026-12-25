package main

import "fmt"

const (
	big  = 1 << 70
	mask = 1<<80 - 1
)

type U8 uint8

func main() {
	var u8 uint8 = mask & 200
	var u16 uint16 = mask & 0xffff
	var n8 U8 = mask & 7
	var b byte = big >> 68
	fmt.Println(u8, u16, n8, b)
}
