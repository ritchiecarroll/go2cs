package main

import "fmt"

func main() {
	a, b := true, false
	for _, v := range []bool{true, false} {
		switch v {
		case a && b:
			fmt.Println(v, "first")
		case a || b:
			fmt.Println(v, "second")
		}
		switch v {
		case !a, b || a:
			fmt.Println(v, "list")
		}
	}
	x, y := 3, 4
	for _, n := range []int{7, 3, 1} {
		switch n {
		case x | y:
			fmt.Println(n, "or")
		case x & y, x &^ 2:
			fmt.Println(n, "and")
		}
	}
}
