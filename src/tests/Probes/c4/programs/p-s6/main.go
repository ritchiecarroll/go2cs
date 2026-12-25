package main

import "fmt"

func more[S ~[]any](s S, b byte) S { return append(s, any(b), any("x")) }

func main() { fmt.Println(more([]any{1}, 2)) }
