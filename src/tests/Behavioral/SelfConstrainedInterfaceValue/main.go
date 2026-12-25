// A value of an interface that constrains its own type parameter, Keyed[T Keyed[T]], over a pointer, beside the interface as a
// constraint, declared here and in another package.
package main

import (
	"fmt"

	"SelfConstrainedInterfaceValue/lib"
)

type Keyed[T Keyed[T]] interface {
	Double() T
	Key() string
}

type S struct{ n int }

func (s *S) Double() *S  { return &S{s.n * 2} }
func (s *S) Key() string { return fmt.Sprint("k", s.n) }

type V int

func (v V) Double() V   { return v * 2 }
func (v V) Key() string { return fmt.Sprint("v", int(v)) }

type Lesser[T any] interface{ Less(T) bool }

func (s *S) Less(o *S) bool { return s.n < o.n }

func twice[T Keyed[T]](x T) T { return x.Double().Double() }

func smaller[T Lesser[T]](a, b T) T {
	if a.Less(b) {
		return a
	}
	return b
}

func keys(ks ...Keyed[*S]) (out []string) {
	for _, k := range ks {
		out = append(out, k.Key())
	}
	return out
}

type holder struct{ k Keyed[*S] }

func (h holder) next() Keyed[*S] { return h.k.Double() }

// Named embeds the interface that constrains its parameter.
type Named[T Keyed[T]] interface {
	Keyed[T]
	Name() string
	Next() T
}

func (s *S) Next() *S     { return &S{s.n + 1} }
func (s *S) Name() string { return "S" }

func embedded() {
	s := &S{7}
	var p Named[*S] = s
	fmt.Println(p.Name(), p.Key(), p.Next().Key(), p.Next().n)
	fmt.Println(p.Double().Key(), p.Double().n)
	var k Keyed[*S] = p
	fmt.Println(k.Key(), k.Double().n, k == Keyed[*S](s))
	var a any = s
	q, ok := a.(Named[*S])
	fmt.Println(ok)
	if ok {
		fmt.Println(q.Next().n)
	}
}

type W struct{ s string }

func (w W) With(s string) W { return W{w.s + s} }
func (w W) Get() string     { return w.s }

func imported() {
	s := &S{7}
	var p lib.Keyed[*S] = s
	fmt.Println(p.Key(), p.Double().Key(), p.Double().n, lib.Twice(&S{1}).Key())
	var a any = p
	_, ok := a.(lib.Keyed[*S])
	back, same := a.(*S)
	fmt.Println(ok, same, back == s)
	a = &S{9}
	k, ok := a.(lib.Keyed[*S])
	fmt.Println(ok)
	if ok {
		fmt.Println(k.Double().Key())
	}
	fmt.Println(lib.Last(p, p.Double()).Key())

	var w lib.Pairing[W, string] = W{"a"}
	fmt.Println(w.With("b").Get())
}

func main() {
	s := &S{7}
	var p Keyed[*S] = s
	fmt.Println(p.Key(), p.Double().Key(), p.Double().n, twice(&S{1}).Key())
	var q Keyed[*S] = s
	fmt.Println(p == q, p == Keyed[*S](&S{7}), p != nil)

	var v Keyed[V] = V(3)
	fmt.Println(v.Key(), v.Double().Key(), twice(V(1)))

	var a any = p
	_, ok := a.(Keyed[*S])
	_, no := a.(Keyed[V])
	back, same := a.(*S)
	fmt.Println(ok, no, same, back == s)
	fmt.Printf("%T %v\n", p, p.Double())

	a = &S{9}
	k, ok := a.(Keyed[*S])
	fmt.Println(ok)
	if ok {
		fmt.Println(k.Double().Key())
	}
	switch x := a.(type) {
	case Keyed[V]:
		fmt.Println("V", x.Key())
	case Keyed[*S]:
		fmt.Println("S", x.Key())
	}

	fmt.Println(keys(s, p, p.Double()), holder{s}.next().Key())
	var none Keyed[*S]
	fmt.Println(none == nil)
	none = (*S)(nil)
	fmt.Println(none == nil)

	var l Lesser[*S] = s
	fmt.Println(l.Less(&S{8}), smaller(s, &S{3}).n)

	embedded()
	imported()
}
