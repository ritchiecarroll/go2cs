package main

import "fmt"

const c64 int64 = -0x7fedcba987654321
const u64 uint64 = 0xfedcba9876543210
const big = 0xffffffffffffffffffff

func main() {
	fmt.Println(int64(c64&0xffffffff-1<<32), uintptr(uint32(u64&0xffffffff)))
	const a, b = big + 1, big / 3
	fmt.Println(a/b, (big+1)>>70, float64(big*2+1))
}
