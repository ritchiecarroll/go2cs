package main

import (
	"context"
	"fmt"

	"ifwit/loser"
)

type ref uint64

// Postings is prometheus's tsdb/index.Postings.
type Postings interface {
	Next() bool
	Seek(v ref) bool
	At() ref
	Err() error
}

type list struct {
	v   []ref
	cur ref
}

func (l *list) At() ref    { return l.cur }
func (l *list) Err() error { return nil }
func (l *list) Seek(v ref) bool {
	for l.cur < v {
		if !l.Next() {
			return false
		}
	}
	return true
}

func (l *list) Next() bool {
	if len(l.v) == 0 {
		return false
	}
	l.cur, l.v = l.v[0], l.v[1:]
	return true
}

type merged[T Postings] struct {
	p   []T
	h   *loser.Tree[ref, T]
	cur ref
}

func newMerged[T Postings](p []T) (*merged[T], bool) {
	return &merged[T]{p: p, h: loser.New(p, ref(1<<63))}, true
}

func (m *merged[T]) Next() bool {
	v, ok := m.h.Pop()
	m.cur = v
	return ok
}

func (m *merged[T]) Seek(v ref) bool {
	for m.cur < v {
		if !m.Next() {
			return false
		}
	}
	return true
}

func (m merged[T]) At() ref { return m.cur }

func (m merged[T]) Err() error {
	for _, p := range m.p {
		if err := p.Err(); err != nil {
			return err
		}
	}
	return nil
}

func Merge[T Postings](_ context.Context, its ...T) Postings {
	if len(its) == 1 {
		return its[0]
	}
	p, ok := newMerged(its)
	if !ok {
		return nil
	}
	return p
}

func all(p Postings) (out []ref) {
	for p.Next() {
		out = append(out, p.At())
	}
	return
}

func main() {
	ctx := context.Background()
	var res []Postings
	res = append(res, &list{v: []ref{1, 4, 9}}, &list{v: []ref{2, 3}}, &list{})
	m := Merge(ctx, res...)
	fmt.Println(all(m), m.Err())
	its := []*list{{v: []ref{5, 7}}, {v: []ref{6}}}
	fmt.Println(all(Merge(ctx, its...)))
	nested := Merge(ctx, Merge(ctx, Postings(&list{v: []ref{1, 8}}), Postings(&list{v: []ref{2}})), Postings(&list{v: []ref{3}}))
	fmt.Println(nested.Seek(3), nested.At(), all(nested))
	x := any(Merge(ctx, Postings(&list{}), Postings(&list{})))
	_, a := x.(*merged[Postings])
	_, b := x.(*merged[*list])
	fmt.Printf("%v %v %T\n", a, b, x)
}
