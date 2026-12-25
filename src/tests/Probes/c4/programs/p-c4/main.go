package main

import "fmt"

func main() {
	x := 1 << 63 >> 1
	var a int64 = -1 << 63
	var h uint64 = 0xffffffff
	const lim = -(1 << 62)
	v := uint64(1<<63 + 1<<62)
	w := uint64(1<<32) * 0xffffffff
	fmt.Println(x, a, h*0xffffffff, lim, v, w, uint64(0xffffffff)*0xffffffff, 0x80000000*2, 0xffffffff*2, 0xffffffff+0xffffffff, 4000000000-1, uint32(0xffffffff-1), 0xffffffff<<4, 0xffffffff&0xf0)
	var i1 int64 = 0xffffffff * 2
	var i2 float64 = 0xffffffff * 2
	i3 := 0xffffffff * 2
	i4 := int64(4000000000 * 2)
	fmt.Println(i1, i2, i3, i4, []int64{4000000000 * 2})
}
