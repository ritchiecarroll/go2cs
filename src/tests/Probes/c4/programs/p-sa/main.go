package main

import "fmt"

func more[S ~[]string](s S) S { return append(s, "x") }

func main() { fmt.Println(more([]string{"a"})) }
