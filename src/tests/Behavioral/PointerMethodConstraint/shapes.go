package main

import (
	"fmt"
	"strconv"
	"sync"
)

// P3's shapes of the same idiom (115029Z a-j), beside main.go's eight.

// a. PT(new(T)), and PT as the result type.
func Make[T any, PT Setter[T]](s string) PT {
	p := PT(new(T))
	p.Set(s)
	return p
}

// b. A nil zero PT, compared, then assigned.
func ZeroThenSet[T any, PT Setter[T]](s string) (bool, T) {
	var p PT
	wasNil := p == nil
	p = new(T)
	p.Set(s)
	return wasNil, *p
}

// c. *p read, *p written, and (*T)(p).
func Swap[T any, PT Setter[T]](v T, s string) (T, T) {
	p := PT(&v)
	before := *p
	var w T
	PT(&w).Set(s)
	*p = w
	q := (*T)(p)
	return before, *q
}

// d. A method value and a closure over p.
func Later[T any, PT Setter[T]](s string) T {
	var v T
	p := PT(&v)
	f := p.Set
	g := func() { f(s + s) }
	g()
	return v
}

// e. PT to an interface, to any, and asserted back.
func Boxed[T any, PT Setter[T]](s string) T {
	var v T
	var i interface{ Set(string) } = PT(&v)
	i.Set(s)
	var a any = PT(&v)
	return *a.(*T)
}

// f. []PT, map[int]PT, and PT passed on with both arguments written.
func setOne[T any, PT Setter[T]](p PT, s string) { p.Set(s) }

func Many[T any, PT Setter[T]](ss []string) []T {
	out := make([]T, len(ss))
	ps := make([]PT, len(ss))
	m := map[int]PT{}
	for i := range ss {
		ps[i] = PT(&out[i])
		m[i] = ps[i]
	}
	for i, s := range ss {
		setOne[T, PT](m[i], s)
	}
	return out
}

// g. A generic type storing PT in a field and returning it.
type Holder[T any, PT Setter[T]] struct{ p PT }

func (h *Holder[T, PT]) Load(s string) PT {
	if h.p == nil {
		h.p = new(T)
	}
	h.p.Set(s)
	return h.p
}

// h. defer through PT on a named result, and the call inside a goroutine.
func Deferred[T any, PT Setter[T]](s string) (v T) {
	defer PT(&v).Set(s)
	return v
}

func InGoroutine[T any, PT Setter[T]](s string) T {
	var v T
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		PT(&v).Set(s)
	}()
	wg.Wait()
	return v
}

// i. A foreign interface beside the pointer term.
type Named struct{ name string }

func (n *Named) Set(s string)   { n.name = s }
func (n *Named) String() string { return "named:" + n.name }

func Describe[T any, PT interface {
	*T
	Set(string)
	fmt.Stringer
}](s string) string {
	var v T
	p := PT(&v)
	p.Set(s)
	return p.String()
}

// j. T that is not a struct, T a generic type instance, and both type arguments written.
type Num int

func (n *Num) Set(s string) { x, _ := strconv.Atoi(s); *n = Num(x) }

type Pair[K any] struct{ A, B K }

func (p *Pair[K]) Set(s string) { p.A, p.B = p.B, p.A; _ = s }

func shapes() {
	fmt.Println(*Make[Ref]("abcd"), *Make[Label]("m"))
	fmt.Println(ZeroThenSet[Ref]("xy"))
	fmt.Println(Swap[Label](Label{L: "OLD"}, "new"))
	fmt.Println(Later[Ref]("ab"), Boxed[Label]("e"))
	fmt.Println(Many[Ref]([]string{"1", "22", "333"}))
	var h Holder[Label, *Label]
	h.Load("a")
	fmt.Println(*h.Load("g"))
	fmt.Println(Deferred[Label]("d"), InGoroutine[Ref]("goes"))
	fmt.Println(Describe[Named]("i"))
	fmt.Println(New[Num]("42"), New[Pair[int]]("x"), New[Ref, *Ref]("both"))
}
