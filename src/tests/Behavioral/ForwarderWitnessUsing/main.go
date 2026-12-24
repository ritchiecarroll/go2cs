// A method of a generic type whose struct holds another package's generic over the type's own parameter: the C# method carries that
// package's constraint in its where clause and nowhere else.
package main

import (
	"fmt"

	"ForwarderWitnessUsing/index"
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

func main() {
	m := index.New([]*list{{v: []uint64{1, 2}}, {v: []uint64{4}}})
	fmt.Println(m.Sum(), m.Err())
	n := index.New([]index.Postings{&list{v: []uint64{5}}})
	fmt.Println(n.Sum(), n.Err())
	c := index.NewCounted([]*list{{v: []uint64{1, 2}}, {v: []uint64{4}}})
	fmt.Println(c.Count())
	fmt.Println(index.NewTop([]*list{{v: []uint64{1, 2}}, {v: []uint64{4}}}).Best())
}
