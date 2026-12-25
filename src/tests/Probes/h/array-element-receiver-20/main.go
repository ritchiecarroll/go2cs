package main

import (
	"fmt"
	"sync"
)

var kept *inner

type inner struct{ v int }

func (i *inner) Keep(v int) { i.v = v; kept = i }
func (i *inner) Set(v int)  { i.v = v }

type mid struct{ inner inner }

type outer struct{ base mid }

type locked struct{ mu sync.Mutex }

type holder struct{ locked locked }

type mids *[2]outer

func gk[A ~[2]outer](p *A, v int) { (*p)[1].base.inner.Keep(v) }

func gm[A ~[2]outer](p *A, v int) {
	f := (*p)[1].base.inner.Set
	f(v)
}

func ga[A ~[2]outer](p *A, v int) {
	q := &(*p)[1].base.inner
	q.v = v
}

func gs[A ~[2]outer](p *A, v int) { (*p)[1].base.inner.Set(v) }

func gl[A ~[2]holder](p *A) { (*p)[1].locked.mu.Lock() }

func dk(np mids, v int) { (*np)[1].base.inner.Keep(v) }

func dm(np mids, v int) {
	f := (*np)[1].base.inner.Set
	f(v)
}

func da(np mids, v int) {
	q := &(*np)[0].base.inner
	q.v = v
}

func main() {
	a := &[2]outer{}
	gk(a, 7)
	fmt.Println("gk", a[1].base.inner.v, kept == &a[1].base.inner)
	gm(a, 9)
	fmt.Println("gm", a[1].base.inner.v)
	ga(a, 10)
	fmt.Println("ga", a[1].base.inner.v)
	gs(a, 11)
	fmt.Println("gs", a[1].base.inner.v)
	h := &[2]holder{}
	gl(h)
	fmt.Println("gl", h[1].locked.mu.TryLock())
	np := mids(&[2]outer{})
	dk(np, 5)
	fmt.Println("dk", np[1].base.inner.v, kept == &np[1].base.inner)
	dm(np, 2)
	fmt.Println("dm", np[1].base.inner.v)
	da(np, 3)
	fmt.Println("da", np[0].base.inner.v)
}
