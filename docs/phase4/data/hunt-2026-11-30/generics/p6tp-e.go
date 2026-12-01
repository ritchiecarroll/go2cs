package main

import (
	"fmt"
	"sort"
)

type Stringer interface{ String() string }

type ID int

func (i ID) String() string { return fmt.Sprint("id", int(i)) }
func (i ID) Key() string    { return fmt.Sprint("k", int(i)) }
func (i ID) Extra() int     { return int(i) * 2 }

type Ref struct{ n int }

func (r *Ref) String() string {
	if r == nil {
		return "nil ref"
	}
	return fmt.Sprint("ref", r.n)
}
func (r *Ref) Key() string { return fmt.Sprint("r", r.n) }

type Multi interface {
	Pair(a int, bs ...string) (int, string)
}

type M struct{ base int }

func (m M) Pair(a int, bs ...string) (int, string) { return m.base + a, fmt.Sprint(bs) }

// D: method expressions on a type parameter.
func call[T any](f func(T) string, x T) string { return f(x) }

func Passed[T Stringer](x T) string { return call(T.String, x) }

func Paren[T Stringer](x T) string { return (T).String(x) }

func Var[T Multi](x T) (int, string) {
	f := T.Pair
	return f(x, 1, "a", "b")
}

type Bag[T Stringer] struct{ xs []T }

func (b Bag[T]) Names() []string {
	f := T.String
	var out []string
	for _, x := range b.xs {
		out = append(out, f(x))
	}
	return out
}

func NilSafe[T Stringer](x T) string { return T.String(x) }

// E: comparable beside methods.
type Keyed interface {
	comparable
	Key() string
}

type Keyed2 interface {
	Keyed
	Extra() int
}

func Same[K Keyed](a, b K) bool { return a == b }

func Uniq[K Keyed](ks ...K) []string {
	seen := map[K]bool{}
	var out []string
	for _, k := range ks {
		if !seen[k] {
			seen[k] = true
			out = append(out, k.Key())
		}
	}
	sort.Strings(out)
	return out
}

func Sum2[K Keyed2](ks ...K) int {
	m := map[K]int{}
	for _, k := range ks {
		m[k] += k.Extra()
	}
	n := 0
	for _, v := range m {
		n += v
	}
	return n
}

func Inline[K interface {
	comparable
	Key() string
}](a, b K) string {
	if a == b {
		return a.Key()
	}
	return a.Key() + b.Key()
}

func main() {
	var nilRef *Ref
	fmt.Println(Passed(ID(1)), Paren(ID(2)), Paren(&Ref{3}), NilSafe(nilRef), NilSafe[Stringer](ID(4)))
	fmt.Println(Var(M{10}))
	fmt.Println(Bag[ID]{[]ID{5, 6}}.Names(), Bag[*Ref]{[]*Ref{{7}}}.Names())
	r := &Ref{8}
	fmt.Println(Same(ID(1), ID(1)), Same(r, r), Same(r, &Ref{8}), Uniq(ID(2), ID(1), ID(2)), Uniq(r, r, &Ref{9}))
	fmt.Println(Sum2(ID(1), ID(1), ID(3)), Inline(ID(1), ID(1)), Inline(ID(1), ID(2)))
}
