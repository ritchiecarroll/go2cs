package main

import "fmt"

func do(f func()) int { f(); return 7 }

type result struct{ msg string }

func run(f func()) *result {
	f()
	return &result{"outer call failed"}
}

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

	var res *result
	if res := run(func() { res = &result{"inner"} }); res != nil {
		fmt.Println("if", res.msg)
	}
	fmt.Println(res == nil)
}
