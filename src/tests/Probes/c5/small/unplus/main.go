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

func main() {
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
