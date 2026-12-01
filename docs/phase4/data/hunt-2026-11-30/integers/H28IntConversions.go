package main

import "fmt"

func main() {
	v := 200
	fmt.Println(int8(v), uint8(v), int16(v))
	w := -1
	fmt.Println(uint8(w), uint16(w), uint32(w), uint64(w), uint(w))
	big := int64(1)<<40 + 5
	fmt.Println(int32(big), int16(big), uint8(big))
	f := 3.99
	g := -3.99
	fmt.Println(int(f), int(g), uint8(f), int64(g))
	var u64 uint64 = 1<<63 + 1
	fmt.Println(int64(u64), float64(u64), float32(u64))
	var i64 int64 = 1<<53 + 1
	fmt.Println(float64(i64), int64(float64(i64)))
	r := 'é'
	fmt.Println(byte(r), int8(r), rune(byte(r)))
	var bb byte = 255
	fmt.Println(int(int8(bb)), int(bb))
}
