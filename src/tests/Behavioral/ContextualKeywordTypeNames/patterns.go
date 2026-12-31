package main

import "fmt"

// Four contextual keywords C# accepts as a type name and reads as something else where it is written: `x is not<T> y`
// is a negated pattern, `from` starts a query and `partial` a declaration at the start of a local function, and
// `case where t:` has no pattern.

type matcher[T any] interface{ match(T) bool }

type above struct{ n int }

func (a above) match(v int) bool { return v > a.n }

type not[T any] struct{ m matcher[T] }

func (n not[T]) match(v T) bool { return !n.m.match(v) }

type from struct{ n int }

type partial struct{ n int }

type where struct{ n int }

func kind(v any) string {
	switch t := v.(type) {
	case not[int]:
		return fmt.Sprint("not ", t.match(1))
	case from:
		return fmt.Sprint("from ", t.n)
	case *partial:
		return fmt.Sprint("partial ", t.n)
	case where:
		return fmt.Sprint("where ", t.n)
	}
	return "none"
}

func patterns() {
	n := not[int]{above{3}}
	var m matcher[int] = n
	fmt.Println("not:", m.match(2), m.match(5), m == matcher[int](not[int]{above{3}}), n == not[int]{above{4}})

	start := func(n int) from { return from{n} }
	some := func(xs ...partial) partial { return xs[len(xs)-1] }
	fmt.Println("from, partial:", start(2) == from{2}, some(partial{1}, partial{6}).n)

	seen := map[any]int{n: 1, from{1}: 2, where{1}: 3}
	fmt.Println("keys:", seen[not[int]{above{3}}], seen[from{1}], seen[where{1}], seen[partial{1}])
	fmt.Println(kind(n), kind(start(8)), kind(&partial{9}), kind(where{7}), kind(partial{9}))

	// A local named like the type hides it, and like another type's does not.
	where := where{4}
	where.n++
	fmt.Println("where:", where.n, where)
}
