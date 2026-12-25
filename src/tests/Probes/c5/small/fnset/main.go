package main

import "fmt"

func keep[I ~func(func(int) bool)](s I) I { return s }

func main() { keep(func(y func(int) bool) { y(1) })(func(n int) bool { fmt.Println(n); return true }) }
