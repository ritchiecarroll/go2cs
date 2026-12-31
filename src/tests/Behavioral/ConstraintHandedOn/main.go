// A type parameter under a constraint with methods is handed to a generic that asks for some of them, or compared and sorted under a
// constraint with types beside its methods. Go looks at the methods and the types; C# at the interfaces that a constraint names.
package main

import (
	"cmp"
	"fmt"
	"slices"
)

type id int
type name string
type temp float64

func (i id) String() string   { return fmt.Sprintf("id%d", int(i)) }
func (n name) String() string { return "n:" + string(n) }
func (t temp) String() string { return fmt.Sprintf("%.1f°", float64(t)) }

type OrdStr interface {
	cmp.Ordered
	fmt.Stringer
}

func sorted[T interface {
	cmp.Ordered
	fmt.Stringer
}](xs []T) (s string) {
	slices.Sort(xs)
	for _, x := range xs {
		s += x.String() + " "
	}
	return
}
func less[T OrdStr](a, b T) (bool, bool, bool, string) {
	return a < b, a >= b, a == b, max(a, b).String()
}

type Box[T cmp.Ordered] struct{ v T }

func (b Box[T]) Max(x T) T { return max(b.v, x) }

type Str[T fmt.Stringer] struct{ v T }

func (s Str[T]) S() string { return s.v.String() }

func boxed[T OrdStr](a, b T) string { return Box[T]{a}.Max(b).String() + Str[T]{b}.S() }

type Num interface {
	~int | ~int64 | ~float64
	String() string
}

func show[T fmt.Stringer](t T) string { return "<" + t.String() + ">" }
func sum[T Num](xs ...T) (t T, s string) {
	for _, x := range xs {
		t += x
	}
	return t, show(t) + Str[T]{t}.S() + t.String()
}
func search[T OrdStr](xs []T, x T) (int, bool) { return slices.BinarySearch(xs, x) }

type Tree[K OrdStr, V any] struct {
	l, r *Tree[K, V]
	k    K
	v    V
}

func (t *Tree[K, V]) Put(k K, v V) *Tree[K, V] {
	if t == nil {
		return &Tree[K, V]{k: k, v: v}
	}
	switch c := cmp.Compare(k, t.k); {
	case c < 0:
		t.l = t.l.Put(k, v)
	case c > 0:
		t.r = t.r.Put(k, v)
	default:
		t.v = v
	}
	return t
}
func (t *Tree[K, V]) Walk(f func(K, V)) {
	if t != nil {
		t.l.Walk(f)
		f(t.k, t.v)
		t.r.Walk(f)
	}
}

func main() {
	ordered()
	merged()
	handed()
	inPlace()
}

func ordered() {
	fmt.Println(sorted([]id{3, 1, 2}), sorted([]name{"b", "a"}), sorted([]temp{2.5, -1}))
	fmt.Println(less(id(1), id(2)))
	fmt.Println(less(name("b"), name("a")))
	fmt.Println(boxed(id(4), id(5)), boxed(name("x"), name("w")))
	fmt.Println(sum(id(1), id(2)))
	fmt.Println(sum(temp(1.5), temp(2)))
	fmt.Println(search([]id{1, 3, 5}, 3))
	var t *Tree[name, int]
	for i, k := range []name{"m", "c", "z", "c"} {
		t = t.Put(k, i)
	}
	t.Walk(func(k name, v int) { fmt.Print(k, "=", v, " ") })
	fmt.Println()
	equal()
}
