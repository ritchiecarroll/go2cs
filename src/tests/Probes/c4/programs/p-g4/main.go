package main

import (
	"fmt"
	"sync"
)

type T struct {
	n  int
	in In
	p  *In
}
type In struct{ k int }

func (i In) show(s string)   { fmt.Print(s, i.k, " ") }
func (i *In) pshow(s string) { fmt.Print(s, i.k, " ") }
func (t T) val(s string)     { fmt.Print(s, t.n, t.in.k, " ") }
func (t *T) ptr(s string)    { fmt.Print(s, t.n, t.in.k, " ") }

type W struct {
	*T
	mu *sync.Mutex
	wg *sync.WaitGroup
	o  *[]int
}

func (w W) run(k int) { w.mu.Lock(); *w.o = append(*w.o, w.n*10+k); w.mu.Unlock(); w.wg.Done() }

type shower interface{ show(string) }

func defers() {
	var t T
	var sh shower
	arr := []In{{1}, {2}, {3}}
	var fn func(string)
	i := 0
again:
	t.n = i
	t.p = &In{i * 3}
	t.in.k = i
	sh = In{i + 5}
	fn = arr[i].show
	defer t.val("a")
	defer t.ptr("b")
	defer t.in.show("c")
	defer t.p.show("d")
	defer t.p.pshow("e")
	defer sh.show("f")
	defer arr[i].show("g")
	defer arr[i].pshow("h")
	defer fn("i")
	defer T.val(t, "j")
	defer fmt.Print("k", t.n, " ")
	defer print()
	arr[i].k += 100
	if i++; i < 3 {
		goto again
	}
	t.n, t.in.k = 7, 7
}

func gos() {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var out []int
	w := W{&T{}, &mu, &wg, &out}
	i := 0
again:
	w.T = &T{n: i}
	wg.Add(1)
	go w.run(i)
	if i++; i < 6 {
		goto again
	}
	wg.Wait()
	s := 0
	for _, v := range out {
		s += v
	}
	fmt.Println(len(out), s)
}

func nested() {
	var fs []func(string)
	i := 0
	x := In{}
top:
	x.k = i
	switch f := x.show; {
	case i%2 == 0:
		fs = append(fs, f, In{i}.show)
	default:
		fs = append(fs, func(s string) { f(s + "!") })
	}
	for _, g := range []func(string){x.show, x.pshow} {
		fs = append(fs, g)
	}
	h := []func(string){x.show}
	m := map[string]func(string){"a": x.show}
	fs = append(fs, h[0], m["a"])
	var q struct{ f func(string) }
	q.f = x.show
	fs = append(fs, q.f)
	if i++; i < 3 {
		goto top
	}
	for _, f := range fs {
		f("z")
	}
	fmt.Println()
}

func main() { defers(); fmt.Println(); gos(); nested() }
