package main

import "fmt"

// A named generic constraint over ANOTHER type parameter of the same declaration: `T into[K]`.
// C# checks `where T : into<K>` as `Name : into<nint>`, closed over the whole instantiation.

type into[K any] interface {
	Into(K) K
}

type Name string

func (n Name) Into(k int) int { return len(n) + k }

type Pair struct{ a, b string }

func (p Pair) Into(k string) string { return p.a + k + p.b }

func apply[K any, T into[K]](v T, k K) K {
	return v.Into(k)
}

// The same constraint on a generic type, recorded where the type is instantiated.
type holder[K any, T into[K]] struct {
	v T
	k K
}

func (h holder[K, T]) run() K { return h.v.Into(h.k) }

// A self-referential one beside it is recorded already: `T lesser[T]`.
type lesser[T any] interface {
	Less(T) bool
}

type Age int

func (a Age) Less(b Age) bool { return a < b }

func minOf[T lesser[T]](a, b T) T {
	if b.Less(a) {
		return b
	}
	return a
}

// A constraint naming itself AND a sibling declared after it: `T pairer[T, U]`, with and without a type term.
type pairer[T, U any] interface {
	With(U) int
}

type pairerI[T, U any] interface {
	~int
	With(U) int
}

type Rank int

func (r Rank) With(u string) int { return int(r) + len(u) }

func pair[T pairer[T, U], U any](t T, u U) int { return t.With(u) }

func pairI[T pairerI[T, U], U any](t T, u U) int { return t.With(u) }

func main() {
	fmt.Println(apply(Name("abc"), 2), apply(Pair{"<", ">"}, "x"))
	fmt.Println(holder[int, Name]{Name("hello"), 1}.run())
	fmt.Println(minOf(Age(5), Age(3)))
	fmt.Println(pair(Rank(1), "z"), pairI(Rank(1), "z"))
}
