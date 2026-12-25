package main

import "fmt"

type list[T any] []T
type ints list[int]

func main() { x := ints{1, 2}; x = append(x, 3); fmt.Println(x, len(x), x[1]) }
