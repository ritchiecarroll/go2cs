package main

import (
	"fmt"
	"time"
)

type S struct {
	N int64
	D time.Duration
	U uint8
}

type I int

func take(n int64) int64 { return n }

func varia(ns ...int) int { return ns[0] }

func ret() int { return 0.25 * 1e3 }

func ret2() (int64, error) { return 0.5 * 4, nil }

const half = 0.5

func main() {
	var a int = 0.5 * 1e3
	var b int64
	b = 0.5 * 1e9
	b += 0.5 * 4
	b = b * (0.5 * 4)
	b = b + 0.5*4
	c := []int64{0.5 * 1e9, 1.5 * 2}
	d := [2]uint8{0.5 * 4}
	e := map[int]int32{0.5 * 4: 0.25 * 8}
	f := S{N: 0.5 * 4, D: 0.1 * 1e9, U: 1.5 * 2}
	g := S{0.5 * 4, 0.1 * 1e9, 1.5 * 2}
	fmt.Println(a, b, c, d, e, f, g)
	fmt.Println(take(0.5*4), varia(0.5*8), int(0.5*4), I(1.5*2), ret())
	fmt.Println(ret2())
	time.Sleep(0.001 * 1e9)
	fmt.Println(half*4+b, b == 0.5*4, b < half*4, b > 0.5*4)
	ch := make(chan int64, 1)
	ch <- 0.5 * 4
	fmt.Println(<-ch, c[0.5*2], 1<<(0.5*4), make([]int, 0.5*4))
	var i I = 2.0 * 1.5
	p := &i
	*p = 2.5 * 2
	fmt.Println(i, time.Duration(1.5*float64(time.Second)))
	switch b {
	case 0.5 * 4:
		fmt.Println("two")
	default:
		fmt.Println("no")
	}
	var x any = int64(0.5 * 4)
	fmt.Println(x, time.Duration(0.5*1e9), 1.5*2*time.Second)
	const k int = 0.5 * 4
	fmt.Println(k, 2.0/0.5+k, -(0.5*4)+k, (0.5*4)*k)
}
