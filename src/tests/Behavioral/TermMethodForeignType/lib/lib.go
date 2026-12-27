// Package lib declares generics whose constraints have a type term beside a method. dateArray and baseDecimal are in the form
// of arrow-go's array package: exported aliases and structs hold them over the types of a third package.
package lib

import (
	"fmt"

	"TermMethodForeignType/kinds"
)

type dateArray[T interface {
	kinds.Date32 | kinds.Date64
	Text() string
}] struct{ values []T }

func (a *dateArray[T]) Value(i int) T { return a.values[i] }

func (a *dateArray[T]) ValueStr(i int) string { return a.values[i].Text() }

func (a *dateArray[T]) Sum() (s T) {
	for _, v := range a.values {
		s += v
	}
	return s
}

type Date32 struct{ dateArray[kinds.Date32] }

type Date64 = dateArray[kinds.Date64]

func NewDate32(v ...kinds.Date32) *Date32 { return &Date32{dateArray[kinds.Date32]{v}} }

func NewDate64(v ...kinds.Date64) *Date64 { return &Date64{v} }

type baseDecimal[T interface {
	kinds.Decimals
	kinds.Num[T]
}] struct{ values []T }

func newDecimal[T interface {
	kinds.Decimals
	kinds.Num[T]
}](v []T) *baseDecimal[T] {
	a := &baseDecimal[T]{}
	a.values = v
	return a
}

func (a *baseDecimal[T]) Total() (t T) {
	for _, v := range a.values {
		t = t.Add(v)
	}
	return t
}

func (a *baseDecimal[T]) String() string { return fmt.Sprint(a.values, a.Total()) }

func equal[T interface {
	kinds.Decimals
	kinds.Num[T]
}](l, r *baseDecimal[T]) bool {
	for i := range l.values {
		if l.values[i] != r.values[i] || l.values[i].Less(r.values[i]) {
			return false
		}
	}
	return true
}

type Decimal128 = baseDecimal[kinds.Dec128]

type Decimal32 struct{ *baseDecimal[kinds.Dec32] }

func NewDecimal128(v ...kinds.Dec128) *Decimal128 { return newDecimal(v) }

func NewDecimal32(v ...kinds.Dec32) Decimal32 { return Decimal32{newDecimal(v)} }

func Equal(l, r any) bool {
	switch l := l.(type) {
	case *Decimal128:
		return equal(l, r.(*Decimal128))
	case Decimal32:
		return equal(l.baseDecimal, r.(Decimal32).baseDecimal)
	}
	return false
}

type builder struct{ refs, length int }

func (b *builder) Retain() { b.refs++ }

func (b *builder) Len() int { return b.length }

type baseBuilder[T interface {
	kinds.Decimals
	kinds.Num[T]
}] struct {
	builder
	sum T
}

func (b *baseBuilder[T]) Append(v T) {
	b.sum = b.sum.Add(v)
	b.length++
}

func (b *baseBuilder[T]) Text() string { return b.sum.String() + fmt.Sprint(b.refs) }

type Dec128Builder struct{ *baseBuilder[kinds.Dec128] }

func NewDec128Builder() *Dec128Builder { return &Dec128Builder{&baseBuilder[kinds.Dec128]{}} }

// Builder is met through two levels of embedding.
type Builder interface {
	Retain()
	Len() int
	Text() string
}

// The functions below are exported, so a program calls them with a type of any package.

func Shown[T interface {
	~int64
	fmt.Stringer
}](v T) string {
	return v.String() + fmt.Sprintf(" %T %v", v, v/3600+1 > 2)
}

// Unused calls no method of its constraint.
func Unused[T interface {
	~int64
	fmt.Stringer
}](v T) string {
	return fmt.Sprintf("%s %T %v", v, v, v/3600+1 > 2)
}

func Bytes[T interface {
	~string | ~[]byte
	Name() string
}](v T) string {
	return fmt.Sprint(v.Name(), len(v), v[0])
}

func Items[S interface {
	~[]E
	Name() string
}, E any](s S) string {
	n := s.Name()
	for i, e := range s {
		n += fmt.Sprint(" ", i, e)
	}
	return n + fmt.Sprint(len(s[1:]), len(append(s, s[0])))
}

func Keys[M interface {
	~map[K]V
	Name() string
}, K comparable, V any](m M, k K) string {
	_, ok := m[k]
	return fmt.Sprint(m.Name(), len(m), ok)
}

func Third[A interface {
	~[3]int
	Name() string
}](a A) string {
	return fmt.Sprint(a.Name(), a[2], len(a))
}

type named interface{ Name() string }

type whole interface{ ~int | ~int64 }

type counted interface {
	whole
	named
	Count() int
}

type Pair[T interface {
	named
	whole
	Next(T) T
}] struct{ A, B T }

func (p Pair[T]) Sum() T { return p.A.Next(p.B) + 1 }

func (p Pair[T]) Text() string { return p.A.Name() + fmt.Sprint(p.A < p.B, p.A == p.B) }

type Tally[T counted] struct{ all []T }

func (t *Tally[T]) Add(v T) { t.all = append(t.all, v) }

func (t *Tally[T]) Total() (n T) {
	for _, v := range t.all {
		n += v * T(v.Count())
	}
	return n
}

func Best[T interface {
	~int | ~int64
	named
}](a, b T) (T, string) {
	if a > b {
		return a, a.Name()
	}
	return b, b.Name()
}

func BestOf[T counted](vs ...T) (r T) {
	for _, v := range vs {
		r, _ = Best(r, v)
	}
	return r
}

type Set[K interface {
	comparable
	named
}, V counted] map[K]V

func (s Set[K, V]) Put(k K, v V) { s[k] = v }

func (s Set[K, V]) Text(k K) string { return k.Name() + s[k].Name() }
