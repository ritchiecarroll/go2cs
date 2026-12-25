package main

import "fmt"

type Lesser[T any] interface{ Less(T) bool }
type item struct{ n int }

func (i *item) Less(j *item) bool { return i.n < j.n }

func swap[T Lesser[T]](xs []T) { if xs[1].Less(xs[0]) { xs[0], xs[1] = xs[1], xs[0] } }

func main() { f := swap[*item]; items := []*item{{2}, {1}}; f(items); fmt.Println(items[0].n) }
