package main

import "fmt"

func one() any { type T struct{}; return T{} }

func check() {
	defer func() {
		r := recover()
		e, ok := r.(error)
		fmt.Println(ok)
		fmt.Println(e)
	}()
	type T struct{}
	_ = one().(T)
}

func main() {
	check()
	defer func() { fmt.Println("done") }()
	type T struct{ a int }
	_ = one().(T)
}
