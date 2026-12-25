package main

import "fmt"

func run() (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = "outer"
		}
	}()
	inner()
	return "inner stopped it"
}
func inner() {
	f := func() { recover() }
	defer func(g func()) { g() }(f)
	panic("x")
}
func main() {
	a := run()
	last := a
	for i := 0; i < 20000; i++ {
		last = run()
	}
	fmt.Println(a, last)
}
