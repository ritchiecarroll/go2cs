package main

import "fmt"

type list[T any] []T
type rec struct{ nil int }

func main() {
	nil := 3
	fmt.Println(list[rec]{0: {nil: 1}}, nil)
}
