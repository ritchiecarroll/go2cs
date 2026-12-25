package main

import "fmt"

func main() {
	u := uint64(65)
	i := int64(66)
	b := byte(67)
	fmt.Println(string(u), string(i), string(b), string(rune(u)), string(uint32(68)), string(uint(69)), string(uintptr(70)))
}
