package main

import "fmt"

type Ob interface{ Kind() string }
type item struct{}

func (*item) Kind() string { return "item" }
func (item) V() string     { return "v" }

type lf[T Ob] func() (T, error)
type visit[T any] func(T) bool

func ck[T Ob](l lf[T]) string        { v, _ := l(); return v.Kind() }
func vis[T any](xs []T, v visit[T])  { for _, x := range xs { if !v(x) { return } } }

func main() {
	fmt.Println(ck(func() (*item, error) { return &item{}, nil }))
	vis([]int{1, 2}, func(i int) bool { fmt.Println(i); return true })
}
