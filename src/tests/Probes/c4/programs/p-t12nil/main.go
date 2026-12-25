package main

import "fmt"

func isNil[T ~*int | ~[]int](p T) bool { return p == nil }

func main() { fmt.Println(isNil([]int(nil)), isNil(new(int))) }
