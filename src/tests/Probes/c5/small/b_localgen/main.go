package main

import "fmt"

func g[T any](v T) string { type box struct{ v T }; return fmt.Sprintf("%T", box{v}) }
func main()               { fmt.Println(g(1), g("a")) }
