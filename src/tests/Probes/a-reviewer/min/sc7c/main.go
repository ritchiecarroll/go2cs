package main

import "fmt"

func do(f func()) int { f(); return 7 }

func main() {
	x := 1
	if x := do(func() { x = 5 }); x > 0 {
		fmt.Println("if", x)
	}
	fmt.Println(x)

	z := 1
	for z := do(func() { z = 9 }); z < 8; z++ {
		fmt.Println("for", z)
	}
	fmt.Println(z)

	w := 1
	switch w := do(func() { w = 3 }); w {
	case 7:
		fmt.Println("switch", w)
	}
	fmt.Println(w)

	a, b := 1, 2
	if a, b := do(func() { a, b = b, a }), 0; a > b {
		fmt.Println("if2", a, b)
	}
	fmt.Println(a, b)
}
