package main

import "fmt"

type Tally struct {
	N    int
	done chan bool
}

func (t *Tally) Set(s string) {
	t.N += len(s)
	if t.done != nil {
		t.done <- true
	}
}
func (t *Tally) Get() string { return fmt.Sprint("tally:", t.N) }

type SetGetter[T any] interface {
	*T
	Set(string)
	Get() string
}

// The receiver is evaluated at the go statement: a is written, not b.
func goThenMove[T any, PT SetGetter[T]](a, b *T, s string) {
	v := a
	go PT(v).Set(s)
	v = b
	_ = v
}

// The same for defer, and for a PT local as the receiver.
func deferThenMove[T any, PT SetGetter[T]](a, b *T, s string) {
	v := a
	defer PT(v).Set(s)
	v = b
	q := PT(a)
	defer q.Set(s + s)
	q = PT(b)
	_ = q
}

func goLocal[T any, PT SetGetter[T]](a, b *T, s string) {
	q := PT(a)
	go q.Set(s)
	q = PT(b)
	_ = q
}

// A PT parameter that is also dereferenced, then passed on and compared.
func deref[T any, PT SetGetter[T]](p PT, other PT) (T, bool, string) {
	v := *p
	p.Set("zz")
	same := p == other
	var x any = p
	_, ok := x.(PT)
	return v, same && ok, sub(p)
}

func sub[T any, PT SetGetter[T]](p PT) string { return p.Get() }

// A PT local whose address is taken.
func addr[T any, PT SetGetter[T]](a, b *T) string {
	q := PT(a)
	pq := &q
	*pq = PT(b)
	q.Set("abc")
	return sub(q)
}

func main() {
	a := Tally{done: make(chan bool)}
	b := Tally{done: make(chan bool, 1)}
	goThenMove[Tally](&a, &b, "four")
	<-a.done
	fmt.Println(a.N, b.N)
	c := Tally{done: make(chan bool)}
	d := Tally{done: make(chan bool, 1)}
	goLocal[Tally](&c, &d, "four")
	<-c.done
	fmt.Println(c.N, d.N)
	var e, f Tally
	deferThenMove[Tally](&e, &f, "ab")
	fmt.Println(e.N, f.N)
	var g Tally
	v, ok, s := deref[Tally](&g, &g)
	fmt.Println(v.N, ok, s)
	var h, i Tally
	fmt.Println(addr[Tally](&h, &i), h.N, i.N)
}
