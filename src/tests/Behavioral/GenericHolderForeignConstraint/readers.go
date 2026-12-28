package main

import (
	"fmt"

	"GenericHolderForeignConstraint/iterators"
	"GenericHolderForeignConstraint/text"
)

type cells []int

func (c cells) Size() int { return len(c) }

type names []string

func (n names) Size() int { return len(n) }

type first struct{ skip int }

func (f first) Read(c cells) int { return c[f.skip] }

func (f first) Sum(rows ...cells) (n int) {
	for _, row := range rows {
		n += row.Size()
	}
	return
}

type last struct{ calls int }

func (l *last) Read(n names) string   { l.calls++; return n[len(n)-1] }
func (l *last) Sum(rows ...names) int { return len(rows) }
func (l *last) Walk(s string) int     { l.calls++; return len(s) }

type local[R text.Row[R, E], E any] interface{ Read(R) E }

func readers() {
	var r iterators.Reader[cells, int] = first{1}
	fmt.Println(r.Read(cells{3, 4}), r.Sum(cells{1}, cells{2, 3}))
	var l local[cells, int] = r
	fmt.Println(l.Read(cells{5, 6}))
	fmt.Println(iterators.ReadBy[cells, int](first{0}, cells{7, 8}))
	fmt.Println(iterators.ReadBy[cells, int](&last{}, cells{7, 8}))
	at := &last{}
	fmt.Println(iterators.ReadBy[names, string](at, names{"a", "b"}))
	fmt.Println(iterators.WalkBy(at, "four"), iterators.WalkBy(at, []byte("x")), at.calls)
}
