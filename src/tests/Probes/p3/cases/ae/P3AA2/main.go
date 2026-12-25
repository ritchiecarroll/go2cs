package main

import "fmt"

const c = 3
const big = 1 << 40

func main() {
	var us []uint
	us = append(us, 1+2)
	us = append(us, c+1)
	us = append(us, 1<<3)
	us = append(us, 1<<40)
	us = append(us, 'a'+1)
	us = append(us, big>>38)
	us = append(us, 1<<3+1)
	fmt.Println(us)
	var u32 []uint32
	u32 = append(u32, 1+2)
	u32 = append(u32, 0xFFFFFFFF-1)
	u32 = append(u32, 1<<31)
	u32 = append(u32, c<<2)
	u32 = append(u32, -1+2)
	fmt.Println(u32)
	var u64 []uint64
	u64 = append(u64, 1+2)
	u64 = append(u64, 1<<63)
	u64 = append(u64, 1<<3+1)
	u64 = append(u64, big+1)
	u64 = append(u64, 'a'*2)
	u64 = append(u64, (5))
	fmt.Println(u64)
	var up []uintptr
	up = append(up, 1+2)
	up = append(up, c)
	fmt.Println(up)
	fmt.Printf("%T %T %T %T\n", us, u32, u64, up)
}
