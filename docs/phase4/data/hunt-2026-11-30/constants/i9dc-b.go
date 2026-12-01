package main

import "fmt"

const g = 9.81
const tenth = 0.1

type F32 float32

func take(f float32) float32 { return f }

var pv float32 = 0.1 * 0.1

const ct float32 = 0.1 * 9.81

func gen[T ~float32 | ~float64]() T { return 0.1 * 0.1 }

func main() {
	var a float32 = 0.1 * 0.1
	b := float32(0.1 + 0.6)
	c := float32(0.1 / 0.3)
	d := take(0.1 * 0.2)
	var e F32 = 0.1 + 9.81
	var x float32 = 2
	f := x * (0.1 * 0.1)
	h := x + 0.1*0.3
	var i float32 = tenth * g
	var j float32 = tenth * 0.1
	k := []float32{0.1 * 0.1, 0.1 / 0.6}
	var l float32 = 0.1 / 1000
	fmt.Println(a, b, c, d, e, f, h, i, j, k, l, pv, ct, gen[float32](), gen[float64]())
	var m float64 = 0.1 * 0.1
	fmt.Println(m, float64(0.1+0.6))
}
