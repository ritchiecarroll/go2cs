package main

import "fmt"

func name[T any](v T) any {
	type box struct{ v T }
	return box{v}
}

func main() {
	a, b := name(1), name("s")
	fmt.Printf("%T %T\n", a, b)
	_, same := a.(interface{ X() })
	fmt.Println(a == name(1), same)
}
