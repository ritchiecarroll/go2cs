package main

import "fmt"

type fn func(int) string

func two() int  { return 2 }
func mk() (int, string) { return 3, "x" }

func main() {
	i, u := 6, uint8(3)
	fmt.Println(-2|i, -1&i, -4^i, -8+i, -3%i, -9*i, i|-2, -2&^i)
	fmt.Println(int64(-2)|int64(i), ^i, -i|1, -2 < i, -5/2)
	x := -2 | i
	x |= -8
	const c = -4
	y := c | i
	z := c + i
	var i8 int8 = 5
	fmt.Println(x, y, z, -3|i8, -128&i8, c&i8, u)
	switch v := func() int { return i + 1 }(); {
	case v == func() int { return 7 }():
		fmt.Println("seven")
	}
	switch i {
	case func() int { return i }():
		fmt.Println("self")
	default:
		fmt.Println("no")
	}
	switch {
	case func(a int) bool { return a == i }(6):
		fmt.Println("lit")
	}
}
