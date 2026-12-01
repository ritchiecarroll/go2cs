package main

import "fmt"

const a1 = 0.1
const b2 = 0.2
const third = 1.0 / 3
const n = 3
const one = 1 + 0i
const ci = 2i

func show(v any) { fmt.Printf("%T %v\n", v, v) }
func f64(f float64) float64 { return f }

func main() {
	g := a1 + b2
	x := a1
	y := a1 * n
	var q = a1 + b2
	var r float64 = a1 + b2
	fmt.Println(g, x, y, q, r)
	show(g)
	show(a1 + b2)
	show(a1)
	fmt.Println(f64(a1+b2), g == 0.3, a1+b2)
	s := []float64{a1 + b2}
	t := struct{ f float64 }{a1 + b2}
	fmt.Println(s, t, third*3 == 1, third*3)
	u := third * 3
	fmt.Println(u)
	v := -one
	w := -ci
	k := one / ci
	fmt.Println(v, w, k, -one, -ci)
	show(v)
}
