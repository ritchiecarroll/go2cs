package main

import "fmt"

func f[T any](v T) { type pt *T; var p pt = &v; fmt.Println(*p) }

func main() { f(1) }
