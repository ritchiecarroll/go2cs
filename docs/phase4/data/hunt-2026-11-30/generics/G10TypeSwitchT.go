package main

import "fmt"

type my struct{}

func (my) String() string { return "my!" }

func Kind[T any](v T) string {
	switch x := any(v).(type) {
	case nil:
		return "nil"
	case int:
		return "int"
	case string:
		return "string:" + x
	case fmt.Stringer:
		return "stringer:" + x.String()
	case []T:
		return "slice of T"
	default:
		return fmt.Sprintf("other %T", x)
	}
}

func Is[T any](x any) bool { _, ok := x.(T); return ok }

func ZeroKind[T any]() string {
	switch any(*new(T)).(type) {
	case nil:
		return "nil"
	case int:
		return "int"
	}
	return "other"
}

func main() {
	fmt.Println(Kind(1), Kind("a"), Kind[any](nil), Kind[error](nil), Kind(3.5), Kind(my{}))
	fmt.Println(Is[int](1), Is[string](1), Is[error](nil), Is[any](nil), Is[fmt.Stringer](my{}), Is[any](3))
	fmt.Println(ZeroKind[int](), ZeroKind[error](), ZeroKind[*int](), ZeroKind[string]())
}
