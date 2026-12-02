package main

import "fmt"

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

func (c *counter) incDone(done chan bool) { c.n++; done <- true }

type getter struct{ x counter }

func (g *getter) get() *counter { return &g.x }

func (g getter) show(tag string) { fmt.Println(tag, g.x.n) }

type mid struct {
	e getter
	c counter
	p *getter
}

type top struct{ *mid }

func mk() top { return top{&mid{p: &getter{}}} }

func reassignMid() {
	r := mk()
	old := r.mid
	defer func() { fmt.Println("reassign mid", old.e.x.n, r.e.x.n, old.c.n, r.c.n, old.p.x.n, r.p.x.n) }()
	defer (*r.e.get()).inc()
	defer r.e.get().inc()
	defer r.c.inc()
	defer r.p.get().inc()
	r.mid = mk().mid
}

func reassignWhole() {
	r := mk()
	old := r.mid
	defer func() { fmt.Println("reassign whole", old.e.x.n, r.e.x.n) }()
	defer (*r.e.get()).inc()
	r = mk()
}

func spawned() {
	r := mk()
	old := r.mid
	done := make(chan bool)
	go (*r.e.get()).incDone(done)
	r.mid = mk().mid
	<-done
	go r.e.get().incDone(done)
	<-done
	fmt.Println("spawned", old.e.x.n, r.e.x.n)
}

func valueReceiver() {
	r := mk()
	defer r.e.show("value receiver deferred")
	defer func() { r.e.show("value receiver closure") }()
	r.e.x.n = 5
}

func looped() {
	var keep []*mid
	func() {
		for i := 0; i < 2; i++ {
			r := mk()
			keep = append(keep, r.mid)
			defer (*r.e.get()).inc()
			defer func() { r.e.get().inc() }()
			r.e.x.n += 10 * (i + 1)
		}
	}()
	fmt.Println("looped", keep[0].e.x.n, keep[1].e.x.n)
}

func closureLater() {
	r := mk()
	old := r.mid
	f := func() { (*r.e.get()).inc() }
	g := (*r.e.get()).inc
	r.mid = mk().mid
	f()
	g()
	fmt.Println("closure later", old.e.x.n, r.e.x.n)
}

func (t *top) viaReceiver() {
	old := t.mid
	defer func() { fmt.Println("via receiver", old.e.x.n, t.e.x.n) }()
	defer (*t.e.get()).inc()
	defer (t).e.get().inc()
	t.mid = mk().mid
}

func main() {
	reassignMid()
	reassignWhole()
	spawned()
	valueReceiver()
	looped()
	closureLater()
	r := mk()
	r.viaReceiver()
}
