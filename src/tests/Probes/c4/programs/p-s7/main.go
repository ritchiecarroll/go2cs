package main

import "fmt"

func more[S ~[]E, E any](s S, e E) S { return append(s, e) }

func main() { fmt.Println(more([]any{1}, 2)) }
