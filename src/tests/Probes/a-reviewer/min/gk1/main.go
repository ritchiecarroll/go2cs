package main

import "fmt"

type A = [3]int

type S struct {
	a [2]int
	n int
}

func named[V any](m map[string]V) (r V, ok bool) {
	r, ok = m["k"]
	return
}

func local[V any](m map[string]V) V {
	var r V
	var ok bool
	r, ok = m["k"]
	_ = ok
	return r
}

func plain[V any](m map[string]V) (r V) {
	r = m["k"]
	return
}

func decl[V any](m map[string]V) V {
	r, ok := m["k"]
	_ = ok
	return r
}

func chanOk[V any](ch chan V) (r V, ok bool) {
	r, ok = <-ch
	return
}

func anyOk[V any](x any) (r V, ok bool) {
	r, ok = x.(V)
	return
}

type Box[V any] struct{ v V }

func field[V any](m map[string]V, b *Box[V]) (ok bool) {
	b.v, ok = m["k"]
	return
}

func elem[V any](m map[string]V, xs []V) (ok bool) {
	xs[0], ok = m["k"]
	return
}

func deref[V any](m map[string]V, p *V) (ok bool) {
	*p, ok = m["k"]
	return
}

func main() {
	m := map[string]A{"k": {1, 2, 3}}
	ms := map[string]S{"k": {a: [2]int{1, 2}, n: 3}}
	{
		r, ok := named(m)
		r[0] = 9
		s, _ := named(ms)
		s.a[0] = 9
		i, _ := named(map[string]int{"k": 4})
		fmt.Println("named", r, ok, s, i, m, ms)
	}
	{
		r := local(m)
		r[1] = 9
		s := local(ms)
		s.a[1] = 9
		fmt.Println("local", r, s, m, ms)
	}
	{
		r := plain(m)
		r[2] = 9
		d := decl(m)
		d[0] = 8
		fmt.Println("plain decl", r, d, m)
	}
	{
		var b Box[A]
		ok := field(m, &b)
		b.v[0] = 7
		xs := make([]A, 1)
		ok2 := elem(m, xs)
		xs[0][1] = 7
		var p A
		ok3 := deref(m, &p)
		p[2] = 7
		fmt.Println("field elem deref", b, xs, p, ok, ok2, ok3, m)
	}
	{
		var x any = A{1, 2, 3}
		r, ok := anyOk[A](x)
		r[0] = 6
		ch := make(chan A, 1)
		ch <- A{1, 2, 3}
		c, ok2 := chanOk(ch)
		c[0] = 6
		fmt.Println("any chan", r, ok, c, ok2, x)
	}
}
