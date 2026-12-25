package main

import (
	"errors"
	"fmt"
)

func do(f func()) int { f(); return 7 }
func run(f func()) error {
	f()
	return errors.New("outer call failed")
}

func main() {
	x := 1
	if x := do(func() { x = 5 }); x > 0 {
		fmt.Println("if", x)
	}
	fmt.Println(x)

	y := 1
	{
		y := do(func() { y += 10 })
		fmt.Println(y)
	}
	fmt.Println(y)

	var err error
	if err := run(func() { err = errors.New("inner") }); err != nil {
		fmt.Println("if", err)
	}
	fmt.Println(err)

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
}
