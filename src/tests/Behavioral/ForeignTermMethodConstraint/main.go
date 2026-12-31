package main

import (
	"fmt"

	"ForeignTermMethodConstraint/dec"
)

// Own is a type of this package that meets the same constraints.
type Own int64

func (o Own) Name() string    { return fmt.Sprint("Own:", int64(o)) }
func (o Own) Less(p Own) bool { return o < p }
func (o Own) Scale(n int) Own { return o * Own(n) }

type vec[T interface {
	dec.Types
	dec.Num[T]
}] struct{ vs []T }

func newVec[T interface {
	dec.Types
	dec.Num[T]
}](vs ...T) *vec[T] {
	return &vec[T]{vs}
}

func (v *vec[T]) sum() (s T) {
	for _, x := range v.vs {
		s = s.Add(x)
	}
	return s
}

// Two embeds, and a caller whose constraint asks for more than the callee's.
func show[T interface {
	dec.Types
	dec.Num[T]
	dec.Named
}](vs ...T) string {
	v := newVec(vs...)
	return v.sum().Name() + "/" + dec.Join(vs)
}

func scale[T interface {
	~int32 | ~int64
	dec.Scaled[T]
}](v T, n int) T {
	return v.Scale(n) + 1
}

func scaleAll[S ~[]T, T interface {
	~int32 | ~int64
	dec.Scaled[T]
}](s S, n int) S {
	out := make(S, len(s))
	for i, v := range s {
		out[i] = scale(v, n)
	}
	return out
}

func name[T dec.Shown](v T) string { return (v + 1).Name() }

func all[T dec.All[T]](a, b T) T { return a.Add(b) }

// The constraint is another package's interface beside this package's type set.
type ints interface{ dec.D32 | Own }

func mixed[T interface {
	ints
	dec.Named
}](v T) string {
	return (v * 2).Name()
}

type key[K comparable, V interface {
	dec.Types
	dec.Num[V]
}] struct {
	m map[K]V
}

func (k key[K, V]) add(at K, v V) { k.m[at] = k.m[at].Add(v) }

type ds []dec.D32

func main() {
	fmt.Println(newVec(dec.D32(1), 2).sum(), newVec(dec.Pair{1, 2}, dec.Pair{3, 4}).sum(), newVec[dec.D64]().sum())
	fmt.Println(show(dec.D32(1), 2), show(dec.D64(5)), show(dec.Pair{1, 1}))
	fmt.Println(scale(dec.D32(4), 3), scale(Own(4), 3), scaleAll(ds{1, 2}, 5), scaleAll([]Own{3}, 2))
	fmt.Println(name(dec.D64(7)), name(Own(8)), all(dec.D32(1), 2), all(dec.Pair{1, 1}, dec.Pair{2, 2}))
	fmt.Println(mixed(dec.D32(3)), mixed(Own(3)))
	fmt.Println(dec.Min(dec.D32(4), 3), dec.Min(Own(4), 9), dec.Total(dec.D32(1), 2, 3), dec.Twice(dec.D64(4)), dec.Twice(Own(4)))
	k := key[string, dec.D64]{map[string]dec.D64{}}
	k.add("a", 1)
	k.add("a", 2)
	fmt.Println(k.m, dec.Join([]dec.D64{1, 2}))
	f := scale[dec.D32]
	fmt.Println(f(1, 1), fmt.Sprintf("%T", k))
	local()
	third()
}
