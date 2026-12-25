package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Tally struct {
	n int
	s string
}

func (t *Tally) Set(s string)   { t.s = s; t.n++ }
func (t *Tally) Get() string    { return fmt.Sprint(t.s, ":", t.n) }
func (t *Tally) Put(k int, v string) string {
	t.n += k
	t.s += v
	return t.s
}
func (t *Tally) Many(sep string, xs ...int) (int, error) {
	for _, x := range xs {
		t.n += x
	}
	if len(xs) == 0 {
		return t.n, errors.New("none" + sep)
	}
	return t.n, nil
}
func (t *Tally) Wait(d time.Duration, b *strings.Builder) time.Duration {
	b.WriteString(t.s)
	return d * 2
}
func (t *Tally) Each(f func(Tally) int, m map[string][]Tally) []int {
	out := []int{f(*t)}
	for _, v := range m[t.s] {
		out = append(out, f(v))
	}
	return out
}
func (t *Tally) lower() int { return -t.n }

type Setter[T any] interface {
	*T
	Set(string)
}

type SetGetter[T any] interface {
	*T
	Set(string)
	Get() string
}

type Full[T any] interface {
	*T
	Set(string)
	Get() string
	Put(int, string) string
}

func setOne[T any, PT Setter[T]](p PT, s string) { p.Set(s) }

// a. chained: Full -> SetGetter -> Setter, and Full -> Setter directly.
func mid[T any, PT SetGetter[T]](p PT, s string) string {
	setOne[T, PT](p, s)
	return p.Get()
}

func top[T any, PT Full[T]](s string) string {
	var v T
	r := mid[T, PT](&v, s)
	setOne[T, PT](&v, s+"!")
	return r + "/" + PT(&v).Put(2, "z") + "/" + PT(&v).Get()
}

// b. inferred type arguments at the forward (no explicit instantiation).
func inferred[T any, PT SetGetter[T]](s string) string {
	var v T
	setOne(PT(&v), s)
	return PT(&v).Get()
}

// c. the instantiated callee as a function value, under defer, in a closure, in a goroutine.
func values[T any, PT SetGetter[T]](s string) string {
	var v T
	f := setOne[T, PT]
	f(&v, s)
	func() {
		defer setOne[T, PT](&v, s+"d")
		setOne[T, PT](&v, s+"c")
	}()
	done := make(chan bool)
	go func() {
		setOne[T, PT](&v, s+"g")
		done <- true
	}()
	<-done
	return PT(&v).Get()
}

// d. special signatures: variadic, two results, imported types, func and map parameters, an unexported method.
type Wide[T any] interface {
	*T
	Many(string, ...int) (int, error)
	Wait(time.Duration, *strings.Builder) time.Duration
	Each(func(T) int, map[string][]T) []int
	lower() int
}

type Wider[T any] interface {
	*T
	Set(string)
	Many(string, ...int) (int, error)
	Wait(time.Duration, *strings.Builder) time.Duration
	Each(func(T) int, map[string][]T) []int
	lower() int
}

func wide[T any, PT Wide[T]](p PT, m map[string][]T, f func(T) int) string {
	a, err := p.Many("!", 1, 2, 3)
	_, err2 := p.Many("?")
	var b strings.Builder
	d := p.Wait(time.Second, &b)
	return fmt.Sprint(a, err, err2, d, b.String(), p.Each(f, m), p.lower())
}

func wider[T any, PT Wider[T]](s string, m map[string][]T, f func(T) int) string {
	var v T
	PT(&v).Set(s)
	return wide[T, PT](&v, m, f)
}

// e. a generic type over the narrower constraint, instantiated and used under the wider one.
type Box[T any, PT Setter[T]] struct{ items []T }

func (b *Box[T, PT]) Put(s string) {
	var v T
	PT(&v).Set(s)
	b.items = append(b.items, v)
}

func boxed[T any, PT SetGetter[T]](ss ...string) []string {
	var b Box[T, PT]
	for _, s := range ss {
		b.Put(s)
	}
	nb := &Box[T, PT]{}
	nb.Put("n")
	out := []string{}
	for i := range b.items {
		out = append(out, PT(&b.items[i]).Get())
	}
	return append(out, PT(&nb.items[0]).Get(), fmt.Sprintf("%T", b))
}

// f. a generic type over the wider constraint whose method forwards.
type Holder[T any, PT SetGetter[T]] struct{ v T }

func (h *Holder[T, PT]) Fill(s string) string {
	setOne[T, PT](&h.v, s)
	return mid[T, PT](&h.v, s+"2")
}

// g. two arrangements of the same two interfaces, and a duplicated argument.
type KV[K comparable, V any, T any] interface {
	*T
	Pair(K, V) string
}

type VK[V any, K comparable, T any] interface {
	*T
	Pair(K, V) string
	Get() string
}

type Mono[X any, T any] interface {
	*T
	Pair(X, X) string
}

func (t *Tally) Pair(k string, v string) string { return k + "=" + v + ";" + t.s }

type Num struct{ last string }

func (n *Num) Pair(k int, v bool) string { n.last = fmt.Sprint(k, v); return n.last }
func (n *Num) Get() string               { return "num " + n.last }

func pairOne[K comparable, V any, T any, PT KV[K, V, T]](p PT, k K, v V) string { return p.Pair(k, v) }

func monoOne[X any, T any, PT Mono[X, T]](p PT, x X) string { return p.Pair(x, x) }

func swapped[V any, K comparable, T any, PT VK[V, K, T]](k K, v V) string {
	var t T
	return pairOne[K, V, T, PT](&t, k, v) + "|" + PT(&t).Get()
}

func same[K comparable, V any, T any, PT interface {
	KV[K, V, T]
	Get() string
}](k K, v V) string {
	var t T
	return pairOne[K, V, T, PT](&t, k, v) + "|" + PT(&t).Get()
}

func doubled[X comparable, T any, PT VK[X, X, T]](x X) string {
	var t T
	return monoOne[X, T, PT](&t, x) + "|" + pairOne[X, X, T, PT](&t, x, x)
}

func main() {
	fmt.Println(top[Tally]("a"))
	fmt.Println(inferred[Tally]("b"))
	fmt.Println(values[Tally]("c"))
	fmt.Println(wider[Tally]("w", map[string][]Tally{"w": {{n: 5}, {n: 7}}}, func(t Tally) int { return t.n * 10 }))
	fmt.Println(boxed[Tally]("x", "y"))
	h := &Holder[Tally, *Tally]{}
	fmt.Println(h.Fill("h"), h.v.n)
	fmt.Println(swapped[bool, int, Num](3, true))
	fmt.Println(same[int, bool, Num](4, false))
	fmt.Println(doubled[string, Tally]("q"))
}
