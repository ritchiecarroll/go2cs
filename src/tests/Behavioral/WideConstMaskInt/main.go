// A mask of a constant past 64 bits is a small constant: as a shift count, an index, a length, a case and a value of
// every integer type.
package main

import "fmt"

const (
	big  = 1 << 70
	mask = 1<<80 - 1
	neg  = -big
)

func counts() {
	x := uint64(1)
	fmt.Println(x << (big & 63))
	fmt.Println(x << (big >> 65 & 63))
	n := 5
	fmt.Println(n << ((1<<100 - 1) & 7))
	fmt.Println(n >> (big >> 70))
	n <<= (1<<80 - 1) & 3
	fmt.Println(n)
}

func main() {
	counts()
	x, s := uint64(3), []int{1, 2, 3, 4}
	var u8 uint8 = 1
	fmt.Println(x<<(big&63|2), x<<(mask&^(mask-3)&7), x>>(mask&1), u8<<(mask&3))
	fmt.Println(s[mask&1], s[:mask&3], 1<<(mask&5), x<<uint(mask&2))
	x <<= mask & 3
	n := 100
	n >>= (mask ^ (mask - 1)) & 7
	fmt.Println(x, n, big&0xff, mask&0xff, neg>>68, mask&0xffff_ffff_ff)
	var i int = mask & 15
	var i8 int8 = mask & 7
	var u uint = mask & 31
	var f float64 = mask & 3
	i += mask & 1
	fmt.Println(i, i8, u, f, i == mask&31, float64(big))
	var a any = mask & 9
	fmt.Printf("%T %v\n", a, a)
	k := mask&6 | 1
	fmt.Println(k, make([]int, mask&3))
	switch n {
	case mask & 63:
		fmt.Println("63")
	case mask & 3:
		fmt.Println("3")
	}
}
