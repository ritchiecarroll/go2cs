package lib

import "slices"

type Row [3]int
type Cell struct{ At [2]int; Name string }

var Rows = [][3]int{{1}, {2}, {3}}
var Empty = [][3]int{}
var Nil [][3]int

func Mk(n int) [][3]int {
	var s [][3]int
	for i := range n {
		s = append(s, [3]int{i})
	}
	return s
}
func Cap() [][3]int                { return make([][3]int, 0, 1) }
func Cells() []Cell                { return append([]Cell(nil), Cell{Name: "a"}, Cell{}, Cell{}) }
func Grow[T any](s []T, n int) []T { return slices.Grow(s, n)[:len(s)+n] }
func Zeros[S ~[]E, E any](s S, n int) S { return append(s, make([]E, n)...) }
func Named() []Row                 { return append([]Row{{}, {}, {}}, Row{4}) }
type Q[T any] struct{ items []T }
func (q *Q[T]) Push(v T)  { q.items = append(q.items, v) }
func (q *Q[T]) All() []T  { return q.items[:cap(q.items)] }
func (q *Q[T]) Extend(n int) { q.items = append(q.items, make([]T, n)...) }
