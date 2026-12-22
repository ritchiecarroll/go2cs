// LocalTypeConstraintProxy guards a FUNCTION-LOCAL type used as the type argument of a generic function whose
// constraint a pointer satisfies only through promoted methods (a constraint proxy). The local type is lifted under
// its enclosing function's prefix (`first_item`), and the proxy must be named from that C# name, the one go2cs-gen
// names it from: spelled from the Go name `item`, the call named a proxy nobody emits (CS0246). Two functions declare
// `item`, so the two proxies must also stay distinct. The embedded type is named `base`, a C# keyword.
package main

import "fmt"

type Namer interface{ Name() string }

type base struct{ n string }

func (b *base) Name() string { return b.n }

func one[T Namer](x T) string { return x.Name() }

// A self-referential constraint: the element's method mentions the element itself.
type Lesser[T any] interface{ Less(T) bool }

type node[T any] struct{ rank int }

func (n *node[T]) Less(other *T) bool { return n.rank < rankOf(other) }

var rankOf func(any) int

func smaller[T Lesser[T]](a, b T) T {
	if a.Less(b) {
		return a
	}
	return b
}

func first() string {
	type item struct{ *base }
	f := one[*item]
	return f(&item{&base{"first value"}}) + " / " + one(&item{&base{"first call"}})
}

func second() string {
	type item struct{ *base }
	f := one[*item]
	return f(&item{&base{"second value"}}) + " / " + one(&item{&base{"second call"}})
}

func third() string {
	type ranked struct {
		*node[ranked]
		label string
	}
	rankOf = func(x any) int { return x.(*ranked).rank }
	a := &ranked{&node[ranked]{2}, "two"}
	b := &ranked{&node[ranked]{1}, "one"}
	pick := smaller[*ranked]
	return smaller(a, b).label + " " + pick(b, a).label
}

// A value type argument meets the same constraint with no proxy, and its instantiation is a func value too. The record
// that lets it (`GoImplement<val, Lesser<val>>`) is written once, by the site and not by the pre-pass that asks first.
type val int

func (v val) Less(other val) bool { return v < other }

func fourth() string {
	pick := smaller[val]
	return fmt.Sprint(pick(9, 4), smaller[val](3, 8))
}

func main() {
	fmt.Println(first())
	fmt.Println(second())
	fmt.Println(third())
	fmt.Println(fourth())
}
