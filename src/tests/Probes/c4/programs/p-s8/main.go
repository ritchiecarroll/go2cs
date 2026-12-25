package main

import "fmt"

func more[S ~[]int](s S) S { return append(s, 5) }

func main() { fmt.Println(more([]int{1})) }
