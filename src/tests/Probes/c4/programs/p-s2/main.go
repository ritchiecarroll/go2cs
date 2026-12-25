package main

import "fmt"

func more[S ~[]any](s S, v any) S { return append(s, v) }

func main() { fmt.Println(more([]any{1}, 2)) }
