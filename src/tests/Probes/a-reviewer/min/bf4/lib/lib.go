package lib

import "fmt"

type Stringer interface{ String() string }

type Keyed interface {
	comparable
	String() string
}

type Eq[T any] interface{ Equal(T) bool }

type ID int

func (i ID) String() string  { return fmt.Sprintf("id%d", int(i)) }
func (i ID) Equal(o ID) bool { return i%10 == o%10 }

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func Strings[T Stringer](xs ...T) []string {
	return Map(xs, func(v T) string { return v.String() })
}

func Join[T Stringer](xs ...T) (s string) {
	for _, x := range xs {
		s += x.String() + "+"
	}
	return
}

func Count[K Keyed](xs ...K) (string, int) {
	order := ""
	m := map[K]int{}
	for _, x := range xs {
		if m[x] == 0 {
			order += x.String() + ";"
		}
		m[x]++
	}
	return order, len(m)
}

func IndexEq[T Eq[T]](xs []T, v T) int {
	for i, x := range xs {
		if x.Equal(v) {
			return i
		}
	}
	return -1
}
