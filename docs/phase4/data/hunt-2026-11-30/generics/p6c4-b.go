package main

import "fmt"

func kind[T any](x any, v T) string {
	switch T := x.(type) {
	case int:
		return fmt.Sprint("int ", T+1, v)
	case string, bool:
		return fmt.Sprint("string or bool ", T, v)
	case nil:
		return fmt.Sprint("nil ", T, v)
	default:
		return fmt.Sprint("other ", T, v)
	}
}

func main() {
	fmt.Println(kind(1, "a"), kind("s", "b"), kind(nil, "c"), kind(2.5, "d"))
}
