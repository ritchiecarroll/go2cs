package main

import (
	"errors"
	"fmt"
)

type myErr struct{}

func (myErr) Error() string { return "e" }

type named int

func (named) String() string { return "n" }

func Is[T any](x any) bool {
	switch x.(type) {
	case T:
		return true
	}
	return false
}

func Bind[T any](x any) string {
	switch v := x.(type) {
	case int:
		return fmt.Sprint("int ", v)
	case T:
		return fmt.Sprintf("T %T", v)
	case nil:
		return "nil"
	default:
		return "other"
	}
}

func Ok[T any](x any) bool {
	_, ok := x.(T)
	return ok
}

func main() {
	fmt.Println(Is[error](myErr{}), Is[fmt.Stringer](myErr{}), Is[error](1), Is[fmt.Stringer](named(1)))
	fmt.Println(Is[any](3), Is[any](nil), Is[int](3), Is[myErr](myErr{}))
	fmt.Println(Bind[error](myErr{}), Bind[error](2), Bind[error](nil), Bind[fmt.Stringer]("s"))
	fmt.Println(Ok[error](myErr{}), Ok[error](errors.New("x")), Ok[any](nil))
	fmt.Println(Is[interface{ Error() string }](myErr{}))
}
