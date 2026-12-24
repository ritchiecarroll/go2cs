package main

import (
	"fmt"
	"time"
)

// Go computes a constant expression exactly and only then gives it a type, so an integer may be written with fractions:
// 0.29 * 100 is the integer 29. In double it is 28.999999999999996, which truncates to 28.

type percent int

type sample struct {
	n int64
	d time.Duration
	u uint8
}

const rate = 0.29
const half = 0.5

func take(n int64) int64 { return n }

func first(ns ...int) int { return ns[0] }

func result() (int64, error) { return 0.5 * 4, nil }

func conversions() {
	fmt.Println(int(0.29*100), uint8(0.57*100), percent(1.15*100), int64(4.35*100))
	fmt.Println(int(rate*100), int64(rate*1e2), time.Duration(0.29*100), 0.29*100*time.Second)
	fmt.Println(int(7.0/2*2), int(-(0.29 * 100)), int(1-0.29*100))
}

func operands(x int, y uint8) {
	fmt.Println(x+0.29*100, x*(0.29*100), x-rate*100, y*(0.29*100), x > 0.29*100)
	fmt.Println(x<<(0.29*100), 1<<(0.5*4), x<<(0.5*4)>>(0.25*4))

	x <<= 0.29 * 100
	x += 0.29 * 100
	fmt.Println(x)

	switch x -= 3 << 29; x {
	case 0.29 * 100:
		fmt.Println("twenty-nine")
	default:
		fmt.Println("other", x)
	}
}

func places() {
	var a int = 0.5 * 1e3
	var b uint8 = 0.29 * 100
	var c percent
	c = 2.5 * 2

	list := []int64{0.5 * 1e9, 0.57 * 100}
	table := map[int]int32{0.5 * 4: 0.25 * 8}
	keyed := sample{n: 0.5 * 4, d: 0.1 * 1e9, u: 1.5 * 2}
	plain := sample{0.5 * 4, 0.1 * 1e9, 1.5 * 2}

	fmt.Println(a, b, c, list, table, keyed, plain)
	fmt.Println(take(0.5*4), first(0.5*8), list[0.5*2], len(make([]int, 0.5*4)))
	fmt.Println(result())

	time.Sleep(0.001 * 1e9)

	ch := make(chan int64, 0.5*2)
	ch <- 0.29 * 100
	fmt.Println(<-ch)

	const typed int = 0.29 * 100
	fmt.Println(typed, 2.0/0.5+typed, (0.5*4)*typed)
}

// A quotient of whole numbers written with a point is a whole number too, and C# divides it in double.
func quotients(x int) {
	var a int = 6 / 2.0
	var b uint8 = 6.0 / 2
	var c percent = 8 / 2.0 * 3
	var d uint64 = 1 / half
	list := []int{9 / 3.0, x + 6/2.0}
	third := func() int { return 6 / 2.0 }
	fmt.Println(a, b, c, d, list, take(8/2.0), b<<(4/2.0), third())
	fmt.Printf("%T\n", third)

	switch x {
	case 6 / 2.0:
		fmt.Println("three")
	}

	var array [6 / 2.0]int
	fmt.Println(len(array), array[4/2.0])

	// a sign before the quotient
	var e percent = -(8 / 2.0)
	signed := []int{-(4.0 / 2), +(9 / 3.0), -(-(6 / 2.0))}
	fmt.Println(take(-(8 / 2.0)), take(-(4.0 / 2)), e, signed, x*-(4.0/2))
}

func main() {
	conversions()
	operands(3, 3)
	places()
	quotients(3)
}
