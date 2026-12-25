package main

import "fmt"

type S struct{ A [2]int }

func list[T ~struct{ A [2]int }](x S) []T { t := T(x); x.A[0] = 100; return []T{t} }

func main() { fmt.Println(list[S](S{[2]int{1, 2}})) }
