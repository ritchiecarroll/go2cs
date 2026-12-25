package main

import "fmt"

const (
	r    = 'a'
	i    = 5
	avo  = 602214076000000000000001
	big3 = 1<<70 + 3<<17
)

func main() {
	a := +r
	b := -r
	c := ^r
	d := r + 1
	e := r - 'b'
	f := r * 2
	g := -i
	h := ^i
	j := (r)
	k := (-r)
	l, m := -r, +i
	var n = -r
	var o = +r
	var p, q = -r, r | 1
	fmt.Println(a, b, c, d, e, f, g, h, j, k, l, m, n, o, p, q)
	fmt.Printf("%T %T %T %T %T %T %T %T %T %T %T %T %T %T %T %T\n", a, b, c, d, e, f, g, h, j, k, l, m, n, o, p, q)
	fmt.Println(-r, +r, ^r, r+1, []any{-r, +i, r << 1, i << 2, r % 7})
	fmt.Println(string(rune(-(-r))), float64(avo), float32(avo), float64(big3), complex128(avo), avo/1e23, avo*1.0, 2.0*avo)
	var x float64 = avo
	x += avo
	x -= big3
	fmt.Println(x, x < avo, x == avo, avo > x, []float64{avo, big3}, map[float64]int{big3: 1}, float32(big3), complex64(avo))
}
