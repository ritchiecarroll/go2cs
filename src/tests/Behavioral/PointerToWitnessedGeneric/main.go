// A type argument that is a pointer to a generic type whose own constraint has methods: Store[T, *Equal[T]].
package main

import (
	"fmt"

	"PointerToWitnessedGeneric/lib"
)

type num struct{ n int }

func (a *num) Hash() int          { return a.n % 4 }
func (a *num) Equals(b *num) bool { return a.n == b.n }

type sizer[T any] interface{ Size(T) int }

type sized[T fmt.Stringer] struct{ extra int }

func (s *sized[T]) Size(v T) int { return len(v.String()) + s.extra }

type label string

func (l label) String() string { return "<" + string(l) + ">" }

type box[T any, S sizer[T]] struct {
	v T
	s S
}

func (b *box[T, S]) total() int { return b.s.Size(b.v) }

func measure[T any, S sizer[T]](s S, vs ...T) (n int) {
	for _, v := range vs {
		n += s.Size(v)
	}
	return n
}

func each[T fmt.Stringer](vs ...T) int {
	return measure[T, *sized[T]](&sized[T]{10}, vs...)
}

func main() {
	s := lib.NewStore[*num, *lib.Equal[*num]](&lib.Equal[*num]{})
	for _, n := range []int{1, 5, 1, 9, 5} {
		v, there := s.Put(&num{n})
		fmt.Print(v.n, " ", there, "; ")
	}
	fmt.Println(s.Comparator().Calls)

	w := lib.NewWords()
	w.Store.Put(&lib.Word{S: "go"})
	_, there := w.Store.Put(&lib.Word{S: "go"})
	var again *lib.Store[*lib.Word, *lib.Equal[*lib.Word]] = w.Store
	fmt.Println(there, again == w.Store, again.Comparator().Calls)

	b := &box[label, *sized[label]]{"abc", &sized[label]{1}}
	b.s.extra++
	fmt.Println(b.total(), measure[label, *sized[label]](b.s, "x", "yz"), each[label]("p", "q"))

	var v any = b
	_, same := v.(*box[label, *sized[label]])
	_, other := v.(*box[label, sizer[label]])
	fmt.Println(same, other)

	shared()
}
