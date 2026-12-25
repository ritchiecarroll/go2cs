package main

import (
	"fmt"

	"github.com/antlr4-go/antlr/v4"
)

type num struct{ n int }

func (a *num) Hash() int { return a.n % 4 }
func (a *num) Equals(o antlr.Collectable[*num]) bool {
	b, ok := o.(*num)
	return ok && a.n == b.n
}

func main() {
	in := antlr.NewInputStream("abc")
	fmt.Println(in.LA(1), in.Size(), in.GetText(0, 2))
	s := antlr.NewJStore[*num, *antlr.ObjEqComparator[*num]](&antlr.ObjEqComparator[*num]{}, antlr.UnknownCollection, "nums")
	for _, n := range []int{1, 5, 1, 9} {
		v, there := s.Put(&num{n})
		fmt.Print(v.n, there, " ")
	}
	fmt.Println(s.Len(), s.Contains(&num{5}), s.Contains(&num{2}))
	m := antlr.NewJMap[*num, string, *antlr.ObjEqComparator[*num]](&antlr.ObjEqComparator[*num]{}, antlr.UnknownCollection, "map")
	m.Put(&num{5}, "five")
	v, ok := m.Get(&num{5})
	_, no := m.Get(&num{1})
	fmt.Println(v, ok, no, m.Len())
	b := antlr.NewBitSet()
	fmt.Println(b, antlr.NewIntervalSet())
}
