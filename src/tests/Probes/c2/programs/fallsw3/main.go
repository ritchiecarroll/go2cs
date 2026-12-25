package main

import "fmt"

func f(n int, stop bool) string {
	s := ""
	switch {
	case n > 0:
		s += "a"
		if stop {
			break
		}
		fallthrough
	case n > 10:
		s += "b"
	case n > -5:
		s += "c"
	default:
		s += "d"
	}
	return s
}

func g(n, x, y int) string {
	s := ""
	switch n {
	case x:
		s += "x"
	case 7:
		s += "7"
		fallthrough
	case y:
		s += "y"
	case x + 0:
		s += "again"
	default:
		s += "d"
	}
	return s
}

func main() {
	fmt.Println(f(1, true), f(1, false), f(20, true), f(-1, true), f(-9, false))
	fmt.Println(g(1, 1, 1), g(7, 1, 2), g(2, 1, 2), g(3, 1, 2), g(7, 7, 7))
}
