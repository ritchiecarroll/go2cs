package lib

import "fmt"

type ID int

func (i ID) Equal(o ID) bool { return i == o }

func (i ID) String() string { return "id" }

type Equaler[T any] interface{ Equal(T) bool }

func IndexEq[T Equaler[T]](ts []T, t T) int {
	for i := range ts {
		if ts[i].Equal(t) {
			return i
		}
	}
	return -1
}

func Makes[S fmt.Stringer](s S) string { return append(make([]S, 0), s)[0].String() }

func Hands[S fmt.Stringer](s S) string { return Makes(s) }

func Sized[S fmt.Stringer](s S) string {
	ss := make([]S, 2)
	ss[0] = s
	return ss[1].String() + ss[0].String()
}

func Valued[S fmt.Stringer](s S) string { return map[string]S{}[s.String()].String() }

func Asserted[S fmt.Stringer](s S) string { _, ok := any(s).(S); return s.String() + fmt.Sprint(ok) }

func Capped[S fmt.Stringer](s S) string {
	ss := make([]S, 0, 2)
	return ss[:cap(ss)][1].String() + s.String()
}

func Unset[S fmt.Stringer](s S) string { return func(S) (r S) { return }(s).String() }
