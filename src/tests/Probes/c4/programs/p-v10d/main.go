package main

import "fmt"

func f[T any](v T) { type L [2]struct{ V T }; var l L; l[0].V = v; fmt.Println(l) }

func main() { f(1) }
