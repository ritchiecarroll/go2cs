package main

import "fmt"

func more[S ~[]error](s S) S { return append(s, fmt.Errorf("x")) }

func main() { fmt.Println(more([]error{})) }
