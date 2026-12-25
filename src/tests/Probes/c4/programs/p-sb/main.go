package main

import "fmt"

func more[S ~[]any](s S) S { return append(s, 1, "x") }

func main() { fmt.Println(more([]any{1})) }
