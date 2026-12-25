package main

import "fmt"

var c = make(chan string, 4)

type a[V any] struct{ v V }

func (r *a[V]) get() V           { c <- "get"; return r.v }
func (r *a[V]) set(v V)          { r.v = v }
func (r *a[V]) nop()             { c <- "nop" }
func (r a[V]) val() V            { c <- "val"; return r.v }
func (r *a[V]) pair() (V, error) { c <- "pair"; return r.v, nil }
func (r *a[V]) arr() [2]V        { c <- "arr"; return [2]V{r.v} }
func (r *a[V]) list() []V        { return []V{r.v} }

type o struct {
	n int
	a[int]
}
type p struct {
	n int
	*a[string]
}
type deep struct {
	n int
	o
}
type g[T any] struct {
	a[T]
	k string
}

type getter[V any] interface{ get() V }
type valer interface{ val() int }
type arrer interface{ arr() [2]int }
type all interface {
	get() int
	set(int)
	nop()
	val() int
	pair() (int, error)
	list() []int
}

func main() {
	x := o{9, a[int]{1}}
	go x.get()
	fmt.Println(<-c)
	go x.nop()
	fmt.Println(<-c)
	go x.val()
	fmt.Println(<-c)
	go x.pair()
	fmt.Println(<-c)
	go x.arr()
	fmt.Println(<-c)
	y := p{1, &a[string]{"s"}}
	go y.get()
	fmt.Println(<-c)
	go y.val()
	fmt.Println(<-c)
	d := &deep{1, x}
	go d.get()
	fmt.Println(<-c)
	go d.val()
	fmt.Println(<-c)
	gg := g[int]{a[int]{5}, "k"}
	go gg.get()
	fmt.Println(<-c)
	gp := &gg
	go gp.pair()
	fmt.Println(<-c)

	var i getter[int] = &x
	fmt.Println(i.get(), <-c)
	var v valer = x
	fmt.Println(v.val(), <-c)
	var ar arrer = &x
	fmt.Println(ar.arr(), <-c)
	var al all = &x
	al.set(7)
	fmt.Println(al.list(), x.v)
	var s getter[string] = y
	fmt.Println(s.get(), <-c)
	al = d
	al.set(8)
	fmt.Println(al.list(), d.v, d.o.v)
	al = gp
	al.set(6)
	fmt.Println(al.list(), gg.v)
	var e any = d
	_, ok := e.(all)
	fmt.Println(ok)
	defer func() { fmt.Println(<-c, <-c) }()
	defer x.get()
	defer al.get()
	f, h := x.get, (*o).pair
	fmt.Println(f(), <-c)
	fmt.Println(h(&x))
	fmt.Println(<-c)
}
