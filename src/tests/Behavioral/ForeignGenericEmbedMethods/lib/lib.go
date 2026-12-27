package lib

import "fmt"

type Gen[T any] struct {
	Name string
	Val  T
}

func (g Gen[T]) Get() string                { return "get " + g.Name }
func (g Gen[T]) Value() T                   { return g.Val }
func (g Gen[T]) With(v T, n int) (T, error) { return v, fmt.Errorf("e%d", n) }
func (g Gen[T]) Self() Gen[T]               { return g }
func (g *Gen[T]) Tag() string               { return "tag " + g.Name }
func (g *Gen[T]) Put(v T) *Gen[T]           { g.Val = v; return g }
func (g *Gen[T]) Each(f func(T))            { f(g.Val) }
func (g Gen[T]) Join(xs ...T) int           { return len(xs) }

type Two[K comparable, V any] struct{ M map[K]V }

func (t Two[K, V]) Len() int      { return len(t.M) }
func (t Two[K, V]) At(k K) V      { return t.M[k] }
func (t *Two[K, V]) Add(k K, v V) { t.M[k] = v }

type S struct{ A int }
type Outer struct{ Gen[string] }
type Ptr struct{ *Gen[int] }
type Both struct {
	Gen[S]
	Two[string, []int]
}
type Deep struct{ Outer }
type Open[T any] struct{ Gen[T] }
type hidden struct{ Gen[bool] }
type Over struct{ hidden }
type Named = Gen[float64]
type Alias struct{ Named }
