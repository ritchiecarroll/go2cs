package main

import "fmt"

type myErr struct{}

func (myErr) Error() string { return "myErr" }

func Is[T any](x any) bool {
	switch x.(type) {
	case T:
		return true
	}
	return false
}

func main() {
	fmt.Println(Is[error](myErr{}), Is[fmt.Stringer](myErr{}), Is[error](1))
}
