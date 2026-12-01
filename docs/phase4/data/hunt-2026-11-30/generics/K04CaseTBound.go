package main

import "fmt"

type myErr struct{}

func (myErr) Error() string { return "myErr" }

func Get[T any](x any) string {
	switch v := x.(type) {
	case T:
		return fmt.Sprintf("T(%v)", v)
	}
	return "none"
}

func main() {
	fmt.Println(Get[error](myErr{}), Get[float64](1.5))
}
