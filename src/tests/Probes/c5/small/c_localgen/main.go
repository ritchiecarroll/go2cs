package main

import "fmt"

func main() { type LS[T any] []T; l := LS[int]{1, 2}; fmt.Println(l, len(l)) }
