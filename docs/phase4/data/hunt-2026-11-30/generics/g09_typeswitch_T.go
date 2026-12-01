package main

import "fmt"

type MyString string

func Kind[T any](v T) string {
	switch x := any(v).(type) {
	case int:
		return fmt.Sprint("int ", x+1)
	case string:
		return "string " + x
	case MyString:
		return "MyString " + string(x)
	case []T:
		return "slice of T"
	case fmt.Stringer:
		return "stringer " + x.String()
	case nil:
		return "nil"
	default:
		return fmt.Sprintf("other %T", x)
	}
}

type St struct{}

func (St) String() string { return "St!" }

func Is[T any](v any) bool {
	_, ok := v.(T)
	return ok
}

func main() {
	fmt.Println(Kind(1), Kind("a"), Kind(MyString("m")), Kind(St{}), Kind(2.5))
	fmt.Println(Kind[any](nil), Kind[error](nil))
	fmt.Println(Is[int](1), Is[int](int64(1)), Is[fmt.Stringer](St{}), Is[error](nil), Is[any](nil))
}
