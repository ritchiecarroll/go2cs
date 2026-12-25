package main

import "fmt"

func more[S ~[]any](s S, b byte) S { return append(s, b, "x") }

func same[S ~[]any](s S) S { return append(s, "x") }

func main() {
	fmt.Println(more([]any{}, 'a'), same([]any{}))
}
