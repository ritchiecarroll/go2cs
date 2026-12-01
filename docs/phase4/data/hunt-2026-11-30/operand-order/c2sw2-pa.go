package main

import "fmt"

var trace []string

func g() (int, int)       { trace = append(trace, "g"); return 1, 2 }
func gx(x int) (int, int) { trace = append(trace, "gx"); return x, x + 1 }
func wrap(a, b int) any   { trace = append(trace, "wrap"); return a + b }
func sum(a, b int) int    { trace = append(trace, "sum"); return a + b }
func pre() int            { trace = append(trace, "pre"); return 5 }
func first() bool         { trace = append(trace, "first"); return true }

func show(name string) {
	fmt.Println(name, trace)
	trace = nil
}

func main() {
	switch v := wrap(g()).(type) {
	case int:
		fmt.Println("bound guard int", v)
	case string:
		fmt.Println("bound guard string", v)
	}
	show("bound guard")

	switch wrap(g()).(type) {
	case int, string:
		fmt.Println("plain guard: int or string")
	default:
		fmt.Println("plain guard: other")
	}
	show("plain guard")

	switch x := pre(); v := wrap(gx(x)).(type) {
	case int:
		fmt.Println("guard with init", v, x)
	}
	show("guard with init")

	switch x := pre(); sum(gx(x)) {
	case 11:
		fmt.Println("tag with init: 11", x)
	default:
		fmt.Println("tag with init: other", x)
	}
	show("tag with init")

	switch {
	case first():
		fmt.Println("label not reached: first")
	case sum(g()) == 3:
		fmt.Println("label not reached: spread")
	}
	show("label not reached")

	switch {
	case sum(g()) == 4, sum(g()) == 3:
		fmt.Println("two spread labels")
	}
	show("two spread labels")

	for i := 0; i < 2; i++ {
		switch v := wrap(gx(i)).(type) {
		case int:
			if v == 1 {
				continue
			}
			fmt.Println("guard in loop", v)
		}
	}
	show("guard in loop")

	func() {
		defer func() { fmt.Println("recovered", recover()) }()
		switch v := wrap(g()).(type) {
		case nil:
			fmt.Println("nil arm", v)
		case error:
			fmt.Println("error arm", v)
		default:
			fmt.Println("default arm", v)
		}
	}()
	show("default arm rebinding")

	x := 3
	switch sum(g()) {
	case x:
		fmt.Println("tag vs variable label")
	}
	show("tag vs variable label")
}
