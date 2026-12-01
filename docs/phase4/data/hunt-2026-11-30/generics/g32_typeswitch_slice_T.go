package main

import "fmt"

func Kind[T any](v any) string {
	switch x := v.(type) {
	case []T:
		return fmt.Sprint("slice ", len(x))
	case map[string]T:
		return fmt.Sprint("map ", len(x))
	case func() T:
		return fmt.Sprint("func ", x())
	case *T:
		return "ptr"
	case chan T:
		return "chan"
	}
	return "other"
}

func main() {
	i := 1
	fmt.Println(Kind[int]([]int{1, 2}), Kind[int](map[string]int{"a": 1}), Kind[int](func() int { return 4 }))
	fmt.Println(Kind[int](&i), Kind[int](make(chan int)), Kind[string]([]int{}), Kind[int](nil))
}
