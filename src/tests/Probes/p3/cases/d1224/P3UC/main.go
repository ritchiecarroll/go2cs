package main

import (
	"fmt"

	"P3UC/index"
	"P3UC/top"
)

type list struct {
	v   []uint64
	cur uint64
}

func (l *list) At() uint64 { return l.cur }

func (l *list) Next() bool {
	if len(l.v) == 0 {
		return false
	}
	l.cur, l.v = l.v[0], l.v[1:]
	return true
}

func (l *list) Rank() int { return len(l.v) }

type summer interface {
	Sum() uint64
}

func lists() []*list { return []*list{{v: []uint64{1, 2}}, {v: []uint64{4}}} }

func main() {
	m := index.New(lists())
	fmt.Println(1, m.Sum(), m.Err())
	n := index.New([]index.Postings{&list{v: []uint64{5}}})
	fmt.Println(2, n.Sum(), n.Err())
	c := index.NewCounted(lists())
	fmt.Println(3, c.Count())
	fmt.Println(4, index.NewTop(lists()).Best())
	m2 := index.New(lists())
	first, ok := m2.First()
	fmt.Println(6, first.Rank(), ok, m2.Each(func(l *list) bool { return l.Rank() > 1 }, &list{v: []uint64{7, 8, 9}}))
	o := top.NewOuter(lists(), lists())
	fmt.Println(7, o.Sum(), o.Count())
	e := top.NewEmb(lists(), 100)
	var s summer = e
	fmt.Println(8, e.Total(), s.Sum(), e.Err())
	fmt.Println(10, index.NewDirect(lists()).Worst(), index.NewSeq(lists()).Sum())
	var s2 summer = index.New(lists())
	f := index.New(lists()).Sum
	fmt.Println(9, s2.Sum(), f())
}
