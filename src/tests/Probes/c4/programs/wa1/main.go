package main

import (
	"cmp"
	"fmt"
	"slices"
)

type closer interface{ Close() int }
type one interface {
	closer
	B() int
}
type two interface {
	closer
	C() int
}
type narrow interface {
	one
	two
	comparable
}
type fresh[T any] interface {
	*T
	one
	two
}
type obj struct{ n int }

func (t *obj) Close() int { return t.n }
func (t *obj) B() int     { return t.n }
func (t *obj) C() int     { return t.n }

type id int

func (i id) String() string { return fmt.Sprint("id", int(i)) }

type holder[S narrow] struct{ v S }

func (h holder[S]) Say() int     { return h.v.Close() }
func mk[T any, P fresh[T]]() int { var t T; return P(&t).Close() }

type list[T fmt.Stringer] []T

func sorted[T fmt.Stringer](compare func(a, b T) int, xs ...T) string {
	l := list[T](xs)
	slices.SortFunc(l, compare)
	return l[0].String()
}

type local[S narrow] struct{ h holder[S] }

func wrap[S narrow](v S) int { l := local[S]{holder[S]{v}}; return l.h.Say() }

func main() {
	fmt.Println(holder[*obj]{&obj{3}}.Say(), mk[obj](), wrap(&obj{4}))
	fmt.Println(sorted(cmp.Compare[id], id(5), id(2)))
}
