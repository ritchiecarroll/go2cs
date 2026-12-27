package main

import "fmt"

func clr[T ~[]int | ~map[string]int](v T) int { clear(v); return len(v) }

func main() { fmt.Println(clr([]int{1}), clr(map[string]int{"a": 1})) }
