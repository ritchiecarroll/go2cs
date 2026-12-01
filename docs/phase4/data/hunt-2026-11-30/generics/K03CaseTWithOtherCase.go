package main

import "fmt"

type myErr struct{}

func (myErr) Error() string { return "myErr" }

func Is[T any](x any) string {
	switch x.(type) {
	case T:
		return "T"
	case int:
		return "int"
	}
	return "none"
}

func main() {
	fmt.Println(Is[error](myErr{}), Is[error](1), Is[int](1), Is[error](nil))
}
