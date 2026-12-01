package main

import (
	"fmt"
	"math"
)

const a1 = 0.1
const b2 = 0.2
const tf float64 = 0.1
const tg float64 = 0.2
const tf32 float32 = 0.1
const n3 = 3

type MyF float64

const mf MyF = 0.1

var pkg = a1 + b2
var pkgT = tf + tg

type H struct{ x float64 }

func take(f float64) float64 { return f }
func takeAny(v any) any       { return v }
func gen[T ~float64](v T) T   { return v }

func main() {
	// typed named constants
	fmt.Println(tf+tg, tf+0.2, 0.1+tg, tf+b2)
	x1 := tf + tg
	var x2 float64 = tf + 0.2
	fmt.Println(x1, x2, take(tf+tg), H{x: tf + tg}.x)
	// literals only
	fmt.Println(0.1+0.2, 0.1+0.2 == 0.3)
	y := 0.1 + 0.2
	fmt.Println(y, take(0.1+0.2))
	// named float type
	fmt.Println(mf+0.2, MyF(a1)+MyF(b2), MyF(a1+b2))
	// float32
	fmt.Println(tf32+0.2, float32(a1)+float32(b2), float32(a1+b2))
	// conversions inside
	fmt.Println(float64(a1)+float64(b2), float64(a1)+b2, float64(n3)/10)
	// unary and nested
	fmt.Println(-(a1 + b2), -a1-b2, (a1+b2)*3, a1*3, 3*a1, a1+b2+0.3)
	// comparison
	fmt.Println(a1+b2 == 0.3, a1+b2 > 0.3, tf+tg == 0.3)
	// math funcs
	fmt.Println(math.Sqrt(a1+b2), math.Pi/3, math.Pi*2, 2*math.Pi/3)
	// package vars
	fmt.Println(pkg, pkgT)
	// any, generic
	fmt.Println(takeAny(a1+b2), gen(a1+b2), gen(tf+tg))
	// compound assign and op with var
	v := 1.0
	v += a1 + b2
	fmt.Println(v, v*(tf+tg))
	// array index/len consts
	const big = 1 << 62
	fmt.Println(big/3.0, float64(big)/3, 1e23+a1, a1/3)
	// complex with float consts
	c := complex(a1+b2, tf+tg)
	fmt.Println(c)
	// switch case and return
	switch a1 + b2 {
	case 0.3:
		fmt.Println("case 0.3")
	default:
		fmt.Println("default")
	}
	var arr [2]float64
	arr[0] = tf + tg
	arr[1] += a1 + b2
	fmt.Println(arr)
	const tsum = tf + tg
	fmt.Println(tsum)
}
