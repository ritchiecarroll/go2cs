package main

import "fmt"

type T struct{ a any }

func k(v any) string        { return fmt.Sprintf("%T:%v", v, v) }
func g[X any](v X) string   { return fmt.Sprintf("%T:%v", v, v) }
func i(v int) int           { return v }
func i64(v int64) int64     { return v }

func main() {
	fmt.Println(-(1 << 40))
	fmt.Println(-(1 << 33), +(1 << 33), ^(1 << 33))
	fmt.Println(k(-(1 << 35)), g(-(1 << 35)), i(-(1 << 35)), i64(-(1 << 35)))
	x := -(1 << 36)
	var y = -(1 << 36)
	var z int = -(1 << 36)
	var w int64 = -(1<<36 - 1)
	fmt.Println(x, y, z, w)
	fmt.Println((1 << 40) >> 38)
	fmt.Println((1<<40)>>38, (1<<40)/(1<<38), (1<<40)%1000, (1<<40)-(1<<39), 5+(1<<40)>>38)
	n := 7
	fmt.Println(n+(1<<33), n+(1<<40)>>38, n*(1<<40)>>38, n-(-(1 << 34)), n < (1<<33), n+(65536*65536)/65536, n+(100000*100000)/100000, n+(1<<33)%1000)
	fmt.Println((65536*65536)/65536, (100000*100000)/100000, 100000*100000/100000, (1<<33)%1000, 1<<33%1000)
	s := []int{(1 << 40) >> 38, 100000 * 100000 / 100000, -(1 << 34)}
	fmt.Println(s, s[(1<<40)>>40], len(s)+(1<<40)>>38)
	var f float64 = (1 << 40) >> 38
	var u8 uint8 = (1 << 40) >> 38
	var u32 uint32 = (1 << 40) >> 10
	var i6 int64 = (1 << 62) / 3 * 2
	fmt.Println(f, u8, u32, i6, u8+(1<<40)>>38, u32*((1<<40)>>38))
	const c = (1 << 40) >> 38
	const d = -(1 << 40)
	fmt.Println(c, d, d/3, T{-(1 << 40)}.a, []any{-(1 << 40), (1 << 40) >> 38})
	for j := 0; j < (1<<40)>>38; j++ {
		fmt.Print(j)
	}
	fmt.Println()
	fmt.Printf("%d %x %T\n", -(1 << 40), (1<<40)>>8, (1<<40)>>8)
	fmt.Println((0xffffffff+1)>>31, (0xffffffff+1)/2, 0xffffffff>>31, (2147483647+1)/2, (2147483647*2)/2, 2147483647*2/2, (3000000000+3000000000)/2)
	a, b := (1<<40)>>38, (2147483647+1)/2
	fmt.Println(a, b)
	if n > (1<<40)>>38 && n != (2147483647+1)>>29 {
		fmt.Println("yes")
	}
	switch n {
	case (1<<40)>>38 + 3:
		fmt.Println("seven")
	}
}
