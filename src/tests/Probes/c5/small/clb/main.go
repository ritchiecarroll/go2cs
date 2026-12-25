package main

import "fmt"

func more[S ~[]any](s S) S { return append(s, "x") }
func moreb[S ~[]any](s S, b byte) S { return append(s, b) }

func main() { fmt.Println(more([]any{1}), moreb([]any{1}, 3)) }
