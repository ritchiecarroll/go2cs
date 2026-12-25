package main

import "fmt"

func main() {
	var x int64 = 1
	var y int64 = -8
	var u uint64 = 1 << 63
	for _, s := range []uint{0, 1, 31, 32, 63, 64, 65, 200} {
		fmt.Println(s, x<<s, y>>s, u>>s, u<<s)
	}
	var b int8 = -1
	var c uint8 = 0x80
	var s8 uint8 = 7
	fmt.Println(b<<s8, b>>s8, c>>s8, c<<1)
	var i32 int32 = 1
	var n int = 33
	fmt.Println(i32<<n, i32<<(n-2))
	var w uint = 3
	fmt.Println(1<<w, int8(1)<<w)
	defer func() { fmt.Println("recovered:", recover()) }()
	neg := -1
	fmt.Println(x << neg)
}
