package main

import (
	"errors"
	"fmt"
)

// A type switch whose case label is a type parameter matches by the type ARGUMENT. When that
// argument is an interface, Go matches by method set, as the comma-ok assertion x.(T) does.

type valErr struct{}

func (valErr) Error() string { return "valErr" }

type ptrErr struct{}

func (*ptrErr) Error() string { return "ptrErr" }

type named int

func (named) String() string { return "named" }

type point struct{ X, Y int }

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

func List[T any](x any) string {
	switch v := x.(type) {
	case T, string:
		return fmt.Sprintf("T or string %v", v)
	}
	return "neither"
}

func Ok[T any](x any) bool {
	_, ok := x.(T)
	return ok
}

func main() {
	// Interface type arguments: matched by method set.
	fmt.Println(Is[error](valErr{}), Is[error](&ptrErr{}), Is[error](ptrErr{}), Is[error](1))
	fmt.Println(Is[fmt.Stringer](named(1)), Is[fmt.Stringer](valErr{}), Is[interface{ Error() string }](valErr{}))
	fmt.Println(Is[error](errors.New("x")), Is[any](3), Is[any](nil))

	// Concrete type arguments: matched by identity.
	fmt.Println(Is[int](3), Is[int](int64(3)), Is[point](point{1, 2}), Is[*point](&point{}), Is[named](1))

	// A binding beside other cases, and in a list.
	fmt.Println(Bind[error](valErr{}), Bind[error](2), Bind[error](nil), Bind[fmt.Stringer]("s"))
	fmt.Println(Bind[int](5), Bind[float64](1.5))
	fmt.Println(List[error](valErr{}), List[error]("s"), List[error](1.5))

	// The comma-ok form answers the same.
	fmt.Println(Ok[error](valErr{}), Ok[error](&ptrErr{}), Ok[error](ptrErr{}), Ok[any](nil))
}
