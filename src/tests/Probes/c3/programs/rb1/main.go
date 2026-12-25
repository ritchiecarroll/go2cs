package main

import "fmt"

func mk() any { return struct{ X, Y int }{1, 2} }

// The struct does not mention the type parameter.
func sum[T any](x any, extra T) (int, T) {
	v, ok := x.(struct{ X, Y int })
	if !ok {
		return -1, extra
	}
	return v.X + v.Y, extra
}

type box[T any] struct{ v T }

func (b box[T]) sum(x any) int { return x.(struct{ X, Y int }).X }

func in(x any) string {
	switch v := x.(type) {
	case struct{ X, Y int }:
		return fmt.Sprint("XY ", v.Y)
	}
	return "none"
}

func which[T any](x any) string {
	switch v := x.(type) {
	case struct{ X, Y int }:
		return fmt.Sprint("XY ", v.Y)
	case T:
		return "T"
	}
	return "none"
}

func same[T any](v T) string {
	var x any = struct{ X int }{3}
	switch w := x.(type) {
	case struct{ X int }:
		return fmt.Sprint("X ", w.X)
	}
	return "none"
}

func main() {
	fmt.Println(sum(mk(), "s"))
	fmt.Println(box[int]{1}.sum(mk()))
	fmt.Println(in(mk()), which[int](mk()), which[int](3), which[string](3))
	fmt.Println(same(1))
}
