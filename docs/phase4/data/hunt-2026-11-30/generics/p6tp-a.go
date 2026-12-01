package main

import "fmt"

type valErr struct{}

func (valErr) Error() string { return "valErr" }

type ptrErr struct{}

func (*ptrErr) Error() string { return "ptrErr" }

type named int

func (named) String() string { return "named" }

// 1: two type-parameter labels, in two cases and in one list.
func Two[T, U any](x any) string {
	switch x.(type) {
	case T:
		return "T"
	case U:
		return "U"
	}
	return "none"
}

func Either[T, U any](x any) string {
	switch v := x.(type) {
	case T, U:
		return fmt.Sprintf("either %v", v)
	}
	return "none"
}

// 2: composite labels over the parameter.
func Shapes[T any](x any) string {
	switch x.(type) {
	case []T:
		return "slice"
	case *T:
		return "pointer"
	case map[string]T:
		return "map"
	case func() T:
		return "func"
	case T:
		return "T"
	}
	return "none"
}

// 3: a constrained parameter, and a switch on a value of the parameter's own type.
func Str[T fmt.Stringer](x any) string {
	switch v := x.(type) {
	case T:
		return "T " + v.String()
	case fmt.Stringer:
		return "stringer " + v.String()
	}
	return "none"
}

func Self[T any](v T) string {
	switch w := any(v).(type) {
	case int:
		return fmt.Sprint("int ", w)
	case T:
		return fmt.Sprintf("T %v", w)
	}
	return "none"
}

// 4: a method of a generic type, the receiver's parameter as the label.
type Box[T any] struct{ v T }

func (b Box[T]) Holds(x any) bool {
	switch x.(type) {
	case T:
		return true
	}
	return false
}

// 5: a typed nil pointer under an interface argument, and nil.
func Nilly[T any](x any) string {
	switch v := x.(type) {
	case nil:
		return "nil"
	case T:
		return fmt.Sprintf("T %T %v", v, any(v) == nil)
	default:
		return fmt.Sprintf("default %T", v)
	}
}

func main() {
	fmt.Println(Two[error, fmt.Stringer](valErr{}), Two[error, fmt.Stringer](named(1)), Two[int, int](3), Two[error, int](1.5))
	fmt.Println(Either[error, int](valErr{}), Either[error, int](4), Either[error, int]("s"))
	fmt.Println(Shapes[int]([]int{1}), Shapes[int](new(int)), Shapes[int](map[string]int{}), Shapes[int](func() int { return 1 }), Shapes[int](2), Shapes[int]("s"))
	fmt.Println(Shapes[error]([]error{nil}), Shapes[error](valErr{}), Shapes[error]([]valErr{}))
	fmt.Println(Str[named](named(1)), Str[named](valErr{}), Str[fmt.Stringer](named(2)))
	fmt.Println(Self(3), Self("s"), Self(valErr{}), Self[error](valErr{}), Self[error](nil))
	fmt.Println(Box[error]{}.Holds(valErr{}), Box[error]{}.Holds(1), Box[int]{}.Holds(1), Box[*ptrErr]{}.Holds(&ptrErr{}))
	fmt.Println(Nilly[error]((*ptrErr)(nil)), Nilly[error](nil), Nilly[*ptrErr]((*ptrErr)(nil)), Nilly[error](3))
}
