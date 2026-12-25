package main

import (
	"context"
	"fmt"
	"reflect"
	"slices"
)

type Watcher struct{ Done <-chan struct{} }

func box[T any](v T) any              { return v }
func Equal[T any](want, got T) bool   { return reflect.DeepEqual(want, got) }
func Same[T any](a, b T) bool         { return any(a) == any(b) }
func EqualAny[T any](v T, w any) bool { return any(v) == w }
func IsZero[T any](v T) bool          { var z T; return any(v) == any(z) }
func ZeroR[T any](v T) bool           { return reflect.ValueOf(v).IsZero() }
func Print[T any](v T) string         { return fmt.Sprintf("%v %T", v, v) }

type Opt[T any] struct{ v T }

func (o Opt[T]) Any() any         { return o.v }
func (o Opt[T]) Is(w any) bool    { return any(o.v) == w }
func (o Opt[T]) Eq(p Opt[T]) bool { return any(o.v) == any(p.v) }

func plain(v <-chan struct{}) any { return v }

func main() {
	var w Watcher
	var n <-chan struct{}
	d := context.Background().Done()
	real := make(chan struct{})
	for _, c := range []struct {
		name string
		c    <-chan struct{}
	}{{"var", n}, {"field", w.Done}, {"nil literal", nil}, {"context", d}, {"made", real}} {
		v := c.c
		want := any((<-chan struct{})(nil))
		fmt.Println(c.name, "plain", plain(v) == want, "box", box(v) == want, "both boxed", box(v) == box(n), "any beside box", any(v) == box(v))
		fmt.Println(c.name, "Equal", Equal(v, n), "Same", Same(v, n), "EqualAny", EqualAny(v, want), "IsZero", IsZero(v), ZeroR(v), "Opt", Opt[<-chan struct{}]{v}.Any() == want, Opt[<-chan struct{}]{v}.Is(want), Opt[<-chan struct{}]{v}.Eq(Opt[<-chan struct{}]{}))
	}
	fmt.Println(Equal(w, Watcher{}), Same(w, Watcher{}), EqualAny(w, Watcher{}), IsZero(w))
	fmt.Println(Print(n), slices.Contains([]<-chan struct{}{n}, nil), slices.Index([]any{any(n)}, box(n)))
	fmt.Println(EqualAny((<-chan struct{})(nil), (<-chan struct{})(nil)), Same((<-chan struct{})(nil), nil), Same(n, (<-chan struct{})(nil)))
}
