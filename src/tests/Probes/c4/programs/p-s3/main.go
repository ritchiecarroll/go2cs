package main

import "fmt"

func more[S ~[]any](s S) S {
	var v any = "x"
	return append(s, v)
}

func main() { fmt.Println(more([]any{1})) }
