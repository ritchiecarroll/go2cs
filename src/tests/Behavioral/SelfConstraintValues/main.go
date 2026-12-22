// SelfConstraintValues instantiates generics under a self-referential constraint at VALUE types: the constraint's own
// package's, a third package's and the standard library's (time.Time). Only the first of them can implement the
// constraint in C#, and only where its package records it, so the others reach the generic through its dynamic witness.
package main

import (
	"fmt"
	"time"

	"SelfConstraintValues/elem"
	"SelfConstraintValues/lib"
)

var start = time.Unix(100, 0).UTC()

func trees() {
	var cents lib.Tree[lib.Cents]
	cents.Insert(3)
	cents.Insert(1)
	var money lib.Tree[lib.Money]
	money.Insert(lib.Money{C: 2})
	money.Insert(lib.Money{C: 1})
	lib.Own.Insert(lib.Money{C: 9})
	fmt.Println(cents.Items, money.Items, lib.Own.Items)

	var vals lib.Tree[elem.Val]
	vals.Insert(elem.Val{N: 5})
	vals.Insert(elem.Val{N: 4})
	var times lib.Tree[time.Time]
	times.Insert(start.Add(time.Second))
	times.Insert(start)
	fmt.Println(vals.Items, times.Items[0].Unix(), times.Items[1].Unix())
	fmt.Printf("%T %T\n", cents, vals)
}

func functions() {
	fmt.Println(lib.MaxOf([]lib.Cents{1, 3, 2}), lib.MaxOf([]elem.Num{1, 3}))
	fmt.Println(lib.Max(lib.Cents(1), 2), lib.Max(elem.Num(3), 2), lib.Max(start, start.Add(1)).Nanosecond())
	a, b := &lib.Ref{C: 4}, &lib.Ref{C: 3}
	fmt.Println(lib.Max(a, b) == a, lib.Max(b, a) == a)
}

func otherConstraint() {
	money := lib.Low[lib.Money]{V: lib.Money{C: 5}}
	money.Meet(lib.Money{C: 3})
	val := lib.Low[elem.Val]{V: elem.Val{N: 5}}
	val.Meet(elem.Val{N: 4})
	fmt.Println(money.V, val.V)
}

// The same constraint and generics, declared here.
type Ordered[T any] interface{ Compare(T) int }

type set[E Ordered[E]] struct{ items []E }

func (s *set[E]) add(v E) bool {
	for _, x := range s.items {
		if x.Compare(v) == 0 {
			return false
		}
	}
	s.items = append(s.items, v)
	return true
}

func newest[E Ordered[E]](s []E) E {
	m := s[0]
	for _, v := range s {
		if v.Compare(m) > 0 {
			m = v
		}
	}
	return m
}

func later[E Ordered[E]](a, b E) E {
	if a.Compare(b) < 0 {
		return b
	}
	return a
}

type stamp struct{ n int }

func (a *stamp) Compare(b *stamp) int { return a.n - b.n }

func local() {
	var vals set[elem.Val]
	fmt.Println(vals.add(elem.Val{N: 1}), vals.add(elem.Val{N: 1}))
	var times set[time.Time]
	fmt.Println(times.add(start), times.add(start), newest([]time.Time{start, start.Add(1)}).Nanosecond())
	var cents set[lib.Cents]
	fmt.Println(cents.add(1), cents.add(2), len(cents.items), newest([]elem.Num{2, 1}))
	fmt.Println(later(start, start.Add(2)).Nanosecond(), later(&stamp{1}, &stamp{2}).n)
}

func behindFunc() {
	n := 0
	stamps := lib.Source[*stamp]{Next: func() *stamp { n++; return &stamp{n} }}
	fmt.Println(stamps.Bigger().n)
	times := lib.Source[time.Time]{Next: func() time.Time { n++; return start.Add(time.Duration(n)) }}
	fmt.Println(times.Bigger().Nanosecond())
	fmt.Println(source[time.Time]{next: func() time.Time { return start }}.agrees(start), source[lib.Cents]{next: func() lib.Cents { return 2 }}.agrees(1))
}

// source holds its E only behind a func, as lib.Source does, and calls no other generic.
type source[E Ordered[E]] struct{ next func() E }

func (s source[E]) agrees(v E) bool { return s.next().Compare(v) == 0 }

func main() {
	trees()
	functions()
	otherConstraint()
	local()
	behindFunc()
}
