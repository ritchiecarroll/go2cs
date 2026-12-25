package main

import "fmt"

type Lesser[T any] interface{ Less(T) bool }
type item struct{ n int }

func (i *item) Less(j *item) bool { return i.n < j.n }

func min2[T Lesser[T]](a, b T) T { if b.Less(a) { return b }; return a }
func minv[T Lesser[T]](xs ...T) T { m := xs[0]; for _, x := range xs { if x.Less(m) { m = x } }; return m }
func swap[T any](xs []T, less func(a, b T) bool) { if less(xs[1], xs[0]) { xs[0], xs[1] = xs[1], xs[0] } }

func main() {
	f := min2[*item]
	fmt.Println(min2(&item{2}, &item{1}).n, f(&item{2}, &item{1}).n, minv(&item{2}, &item{1}).n)
	items := []*item{{2}, {1}}
	swap(items, (*item).Less)
	g := swap[*item]
	g(items, func(a, b *item) bool { return a.n > b.n })
	fmt.Println(items[0].n)
}
