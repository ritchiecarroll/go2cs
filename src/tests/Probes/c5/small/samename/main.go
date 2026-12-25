package main

import "fmt"

func a() any { type T struct{ x int }; return T{1} }
func b(x any) {
	type T struct{ x int }
	defer func() { fmt.Println(recover().(error).Error()) }()
	_ = x.(T)
}
func main() { b(a()) }
