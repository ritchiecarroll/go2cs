package main

import "fmt"

type myErr struct{}

func (myErr) Error() string { return "myErr" }

func Is[T any](x any) bool {
	_, ok := x.(T)
	return ok
}

func main() {
	fmt.Println(Is[error](myErr{}), Is[fmt.Stringer](myErr{}), Is[error](1))
}
