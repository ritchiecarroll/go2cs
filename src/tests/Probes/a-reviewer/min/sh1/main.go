package main

import "fmt"

type Flags uint64

func main() {
	for _, n := range []int{3, 31, 32, 40, 63} {
		x := 1 << (n & 63)
		var y int = 1 << (n & 63)
		var z int64 = 1 << (uint(n) & 63)
		u := uint64(1) << (n & 63)
		mask := 1<<(n&63) - 1
		var f Flags = 1 << (n % 64)
		w := 1 << uint8(n&63)
		fmt.Println(n, x, y, z, u, mask, f, w)
		fmt.Println(n, 1<<(n&63), 1<<(n%64), fmt.Sprint(1<<(n&63)), []any{1 << (n & 63)}, 1<<(n&63) > 0)
		var a any = 1 << (n & 63)
		fmt.Printf("%T %v\n", a, a)
		if 1<<(n&63) == x {
			fmt.Println("same")
		}
		s := make([]int, 2)
		s[0] = 1 << (n & 63)
		s[1] |= 1 << (n & 63)
		fmt.Println(s, x&(1<<(n&63)) != 0, uint64(x)|1<<(n&63))
	}
}
