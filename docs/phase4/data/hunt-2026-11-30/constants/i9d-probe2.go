package main

import "fmt"

const a1 = 0.1
const b2 = 0.2
const third = 1.0 / 3

type S struct{ x float64 }

func take(f float64) float64 { return f }

func ret() float64 { return a1 + b2 }

func main() {
	var h = a1 + b2
	var h2 float64 = a1 + b2
	var h3 float64
	h3 = a1 + b2
	var i interface{} = a1 + b2
	s := S{x: a1 + b2}
	xs := []float64{a1 + b2}
	m := map[string]float64{"k": a1 + b2}
	fmt.Println(a1 + b2)
	fmt.Println(h, h2, h3, i, s.x, xs[0], m["k"], take(a1+b2), ret())
	fmt.Println(h == 0.3, a1+b2 == 0.3, third*3 == 1)
	v := 1.0
	v += a1 + b2
	fmt.Println(v, v*(a1+b2), third*3)
	var f32 float32 = a1 + b2
	fmt.Println(f32, float32(a1)+float32(b2))
}
