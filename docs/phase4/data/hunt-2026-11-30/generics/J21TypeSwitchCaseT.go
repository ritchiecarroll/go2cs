package main

import "fmt"

type myErr struct{}

func (myErr) Error() string { return "myErr" }

func Match[T any](x any) string {
	switch v := x.(type) {
	case T:
		return fmt.Sprintf("T(%v)", v)
	case int, string:
		return fmt.Sprintf("int-or-string %T", v)
	case nil:
		return "nil"
	}
	return "none"
}

func main() {
	fmt.Println(Match[float64](1.5), Match[float64](1), Match[float64]("s"), Match[float64](nil), Match[float64](true))
	fmt.Println(Match[error](myErr{}), Match[error](nil), Match[int](3), Match[fmt.Stringer](3))
}
