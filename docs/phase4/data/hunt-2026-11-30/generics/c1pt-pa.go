package main

import (
	"fmt"
	"strings"
)

type Ref struct{ N int }

func (r *Ref) Set(s string)   { r.N = len(s) }
func (r *Ref) String() string { return fmt.Sprint("ref", r.N) }

type Num int

func (n *Num) Set(s string) { *n = Num(len(s)) }

type Pair[K comparable] struct {
	k K
	s string
}

func (p *Pair[K]) Set(s string) { p.s = s }

type Setter[T any] interface {
	*T
	Set(string)
}

// a: PT(new(T)), the most common construction
func Make[T any, PT Setter[T]](s string) PT {
	p := PT(new(T))
	p.Set(s)
	return p
}

// b: a zero PT is nil; a PT variable assigned later
func Lazy[T any, PT Setter[T]](s string) (bool, T) {
	var p PT
	was := p == nil
	p = new(T)
	p.Set(s)
	return was, *p
}

// c: deref, a write through PT, and (*T)(p)
func Swap[T any, PT Setter[T]](p PT, v T) T {
	old := *p
	*p = v
	q := (*T)(p)
	_ = q
	return old
}

// d: a method value and a closure over PT
func Later[T any, PT Setter[T]](v *T) func(string) {
	p := PT(v)
	f := p.Set
	return func(s string) { f(strings.Repeat(s, 2)) }
}

// e: PT handed to an interface and to any; an assertion back
func Via[T any, PT Setter[T]](v *T, s string) bool {
	var i interface{ Set(string) } = PT(v)
	i.Set(s)
	var a any = PT(v)
	_, ok := a.(*T)
	return ok
}

// f: PT in a slice and a map, and passed on to another generic function
func Each[T any, PT Setter[T]](ps []PT, s string) int {
	m := map[int]PT{}
	for i, p := range ps {
		m[i] = p
		setOne[T, PT](p, s)
	}
	return len(m)
}

func setOne[T any, PT Setter[T]](p PT, s string) { p.Set(s) }

// g: a generic type that stores PT, and a method returning it
type Holder[T any, PT Setter[T]] struct{ p PT }

func (h *Holder[T, PT]) Get() PT {
	if h.p == nil {
		h.p = new(T)
	}
	return h.p
}

// h: defer and go on a PT method
func Deferred[T any, PT Setter[T]](s string) (v T) {
	defer PT(&v).Set(s)
	done := make(chan bool)
	go func() { PT(&v).Set("x"); done <- true }()
	<-done
	return
}

// i: a constraint with a second, foreign interface (fmt.Stringer) beside the pointer term
type Shown[T any] interface {
	*T
	Set(string)
	fmt.Stringer
}

func Show[T any, PT Shown[T]](s string) string {
	var v T
	p := PT(&v)
	p.Set(s)
	return p.String()
}

func main() {
	fmt.Println(*Make[Ref]("abc"), *Make[Num]("abcd"), Make[Pair[int]]("s").s)
	fmt.Println(Lazy[Ref]("zz"))
	r := Ref{1}
	fmt.Println(Swap(&r, Ref{5}), r)
	n := Num(0)
	Later[Num](&n)("ab")
	fmt.Println(n, Via[Ref](&r, "seven77"), r)
	a, b := Ref{}, Ref{}
	fmt.Println(Each([]*Ref{&a, &b}, "four"), a, b)
	var h Holder[Num, *Num]
	h.Get().Set("xyz")
	fmt.Println(*h.Get(), New2[Ref, *Ref]("explicit"))
	fmt.Println(Deferred[Ref]("deferred"), Show[Ref]("st"))
}

// j: both type arguments written out
func New2[T any, PT Setter[T]](s string) T {
	var v T
	PT(&v).Set(s)
	return v
}
