package main

import "fmt"

type pt struct{ X, Y int }

func use[T ~struct{ X, Y int }](v T) T { var z T; fmt.Println(v == z); return v }

func main() { fmt.Println(use(pt{1, 2}), use(struct{ X, Y int }{})) }
