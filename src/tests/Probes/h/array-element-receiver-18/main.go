package main

import (
	"fmt"
	"sync"
)

var kept *inner

type inner struct{ v int }

func (i *inner) Keep(v int) { i.v = v; kept = i }

type mid struct{ inner inner }

type outer struct{ base mid }

type locked struct{ mu sync.Mutex }

func wk(p *[2]outer, v int) { (*p)[1].base.inner.Keep(v) }

func wl(p *[2]locked) { (*p)[1].mu.Lock() }

func wa(p *[2]outer) *outer { return &(*p)[1] }

func main() {
	a := &[2]outer{}
	wk(a, 7)
	fmt.Println(a[1].base.inner.v, kept == &a[1].base.inner)
	l := &[2]locked{}
	wl(l)
	fmt.Println(l[1].mu.TryLock())
	wa(a).base.inner.v = 3
	fmt.Println(a[1].base.inner.v)
}
