package main

import (
	"fmt"
	"sync"
)

type N int

func (n N) print(tag string)   { fmt.Println(tag, int(n)) }
func (n *N) pprint(tag string) { fmt.Println(tag, int(*n)) }
func (n N) add(m N)            { fmt.Println("add", int(n+m)) }

type C struct {
	n  int
	nn N
}

func (c C) print(tag string)   { fmt.Println(tag, c.n) }
func (c *C) pprint(tag string) { fmt.Println(tag, c.n) }

type W struct{ *C }
type V struct{ C }

type I interface{ print(tag string) }
type SI struct{ I }

var g = C{n: 1}
var gn N = 1

func deferred() {
	n := N(1)
	defer n.print("n")
	defer n.add(n)
	n = 2

	e := N(1)
	pe := &e
	defer e.print("e")
	defer e.pprint("ep")
	*pe = 2

	w := W{&C{n: 1}}
	defer w.print("w")
	defer w.pprint("wp")
	w.n = 9

	pv := &V{C{n: 1}}
	defer pv.print("pv")
	pv.n = 9

	t := C{n: 1}
	defer t.print("t")
	defer t.pprint("tp")
	t.n = 9

	defer g.print("g")
	defer gn.print("gn")
	g.n = 9
	gn = 9

	var i I = C{n: 1}
	defer i.print("i")
	i = C{n: 9}

	psi := &SI{C{n: 1}}
	defer psi.print("psi")
	psi.I = C{n: 9}

	c := C{nn: 1}
	defer c.nn.print("c.nn")
	c.nn = 9

	k := N(1)
	defer func() { k.print("closure") }()
	defer k.print("k")
	k = 9

	for j := N(0); j < 2; j++ {
		defer j.print("j")
	}
}

func spawned() {
	var wg sync.WaitGroup
	gate := make(chan bool)
	out := make(chan string, 8)
	run := func(tag string, v int) { <-gate; out <- fmt.Sprint(tag, v); wg.Done() }
	_ = run
	n := N(1)
	w := W{&C{n: 1}}
	t := C{n: 1}
	wg.Add(4)
	go n.send(gate, out, &wg)
	go w.send(gate, out, &wg)
	go t.send(gate, out, &wg)
	go gn.send(gate, out, &wg)
	n = 9
	w.n = 9
	t.n = 9
	gn = 5
	close(gate)
	wg.Wait()
	close(out)
	sum := map[string]bool{}
	for s := range out {
		sum[s] = true
	}
	fmt.Println(sum["n1"], sum["c1"], sum["n9"], len(sum))
}

func (n N) send(gate chan bool, out chan string, wg *sync.WaitGroup) {
	<-gate
	out <- fmt.Sprint("n", int(n))
	wg.Done()
}

func (c C) send(gate chan bool, out chan string, wg *sync.WaitGroup) {
	<-gate
	out <- fmt.Sprint("c", c.n)
	wg.Done()
}

func main() {
	deferred()
	spawned()
}
