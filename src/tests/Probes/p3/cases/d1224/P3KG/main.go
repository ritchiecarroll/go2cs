package main

import "fmt"

const (
	big  = 1 << 70
	mask = 1<<80 - 1
)

type M8 int8

func main() {
	x := 1
	fmt.Println(x<<(mask&3), x|mask&8, x+int(M8(mask&7)), int8(x)+mask&7, int64(x)<<(big>>68))
	var u32 uint32 = big>>40 | mask&1
	var up uintptr = mask & 77
	var i64 int64 = mask & (1<<62 - 1)
	var u64 uint64 = mask & (1<<64 - 1)
	var i int = mask & 1 << 40
	fmt.Println(u32, up, i64, u64, i)
}
