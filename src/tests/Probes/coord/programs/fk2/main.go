package main

import (
	"fmt"
	"time"
)

type Level int32

const (
	third = 6 / 2.0
	half  = 0.5
	neg   = -(9.0 / 3)
	fl    = 7.0
)

func f(n int) int { return n + 1 }

func l(n Level) Level { return n }

func fl64(x float64) float64 { return x }

func fl32(x float32) float32 { return x }

func r() int { return -(4.0 / 2) }

func main() {
	var a int = -(4.0 / 2)
	var b Level = -(6.0 / 3)
	c := []int{-(4.0 / 2), -(half * 4), +(8 / 2.0), -third, neg}
	fmt.Println(f(-(4.0 / 2)), f(+(4.0 / 2)), f(-(-(4.0 / 2))), f(-((4.0 / 2))), f(-(third * 2)), f(-third), f(neg))
	fmt.Println(a, b, c, r(), l(-(6 / 2.0)))
	var d time.Duration = -(4.0 / 2) * time.Second
	fmt.Println(d, -(half*2)*time.Second, time.Duration(-(3.0/1.5)))
	fmt.Println(fl64(-(1.0/4)), fl64(-(4.0/2)), fl32(-(1.0/3)), -(4.0/2), any(-(4.0/2)), -(1.0/8))
	var x float64 = -(4.0 / 2)
	var y complex128 = -(4.0 / 2)
	x += -(1.0 / 4)
	fmt.Println(x, y, a == -(4.0/2), a*-(4.0/2), 3-(4.0/2), -(fl/2), int8(-(9.0/3)))
	var u uint8 = -(-(4.0 / 2))
	u -= -(-(2.0 / 2))
	fmt.Println(u, ^int(4.0/2), 1<<+(4.0/2))
}
