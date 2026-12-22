// Named constants in their silent corners: a sign before one, a rune constant in an expression that declares a variable,
// and a constant past 64 bits, which Go rounds to the nearest float.
package main

import "fmt"

type deg float64
type cel int

const (
	f   = 0.25
	i   = 3
	c   = 1 + 2i
	b   = 1 << 70
	r   = 'a'
	odd = 1<<70 + 1<<18 - 1
)

func show(x float64, y int) { fmt.Println(x, y) }

func signs() {
	var a float64 = +f
	var d float32 = +f
	var g deg = +f
	var n int = +i
	var h cel = +i
	var u uint8 = +i
	var z complex128 = +c
	var big float64 = -b
	var big2 float64 = +b
	x := +f
	y := +i
	w := +r
	fmt.Println(a, d, g, n, h, u, z, big, big2, x, y, w)
	show(+f, +i)
	var bf float32 = -b
	var bg deg = -b
	var bc complex128 = -b
	var bs complex64 = +(b)
	fmt.Println(bf, bg, bc, bs, a - -b, float64(-b), complex128(+b), []float64{-b, b}, -b < a)
	var near float64 = odd
	fmt.Println(near == 1180591620717411565568, near, float64(odd), odd/(1<<60), odd*1.0 == near)
	fmt.Println(+f, +i, +c, -f, -i, -c, +f*2, a*+f, n*+i, +f+a, []float64{+f}, []int{+i, -i}, float64(+f), int(+i), a == +f, n > +i)
}

const (
	first = 'x'
	avo   = 602214076000000000000001
	big3  = 1<<70 + 3<<17
)

func declared() {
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

func main() {
	signs()
	declared()
	next := first + 1
	fmt.Println(next, string(next))
}
