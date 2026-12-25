package main

import (
	"fmt"
	"sync"
)

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

func (i *inner) Add(n int) { i.v += n }

var kept *inner

func (i *inner) Keep(v int) {
	i.v = v
	kept = i
}

type base struct{ inner }

type outer struct{ base }

type shard struct{ mu sync.Mutex }

type wshard struct{ shard }

type holder struct{ arr [3]outer }

type arrs struct {
	wsh [2]wshard
	sh  [2]shard
	arr [2]outer
	hs  [2]holder
}

func (a *arrs) lockIn(i int) { a.wsh[i].shard.mu.Lock() }

func explicitKeep(p *arrs, v int) { (*p).arr[1].base.inner.Keep(v) }

func gk[A ~[2]outer](p *A, v int) { (*p)[1].base.inner.Keep(v) }

func main() {
	ah := &arrs{}
	ah.wsh[1].shard.mu.Lock()
	fmt.Println("a1 wsh lock:", !ah.wsh[1].shard.mu.TryLock())
	ah.arr[1].base.inner.Keep(1)
	fmt.Println("a2 keep:", ah.arr[1].v, kept == &ah.arr[1].inner)
	ah.arr[1].base.Keep(2)
	fmt.Println("a3 base keep:", ah.arr[1].v)
	f := ah.arr[0].base.inner.Keep
	f(4)
	fmt.Println("a4 method value:", ah.arr[0].v)
	ah.lockIn(0)
	fmt.Println("a5 lock in method:", !ah.wsh[0].shard.mu.TryLock())
	ah.arr[1].Keep(3)
	fmt.Println("a6 elem keep:", ah.arr[1].v, kept == &ah.arr[1].base.inner)
	explicitKeep(ah, 7)
	fmt.Println("a7 explicit keep:", ah.arr[1].v)
	ah.hs[1].arr[2].base.inner.Add(15)
	fmt.Println("a8 two arrays:", ah.hs[1].arr[2].v)
	ahp := &[2]holder{}
	(*ahp)[1].arr[2].inner.Add(15)
	fmt.Println("a9 ahp:", ahp[1].arr[2].v)

	// controls
	ah.sh[1].mu.Lock()
	fmt.Println("c1 one field:", !ah.sh[1].mu.TryLock())
	ah2 := &arrs{}
	ah2.wsh[0].mu.Lock()
	fmt.Println("c2 promoted:", !ah2.wsh[0].mu.TryLock())
	sl := []outer{{}, {}}
	sl[1].base.inner.Keep(9)
	fmt.Println("c3 slice:", sl[1].v, kept == &sl[1].inner)
	var la [2]outer
	la[1].base.inner.Keep(10)
	fmt.Println("c4 local:", la[1].v, kept == &la[1].inner)
	var hv arrs
	hv.arr[1].base.inner.Keep(11)
	fmt.Println("c5 value holder:", hv.arr[1].v)

	// channel head (SILENT) and type parameter arms
	chp := make(chan *outer, 1)
	op := &outer{}
	chp <- op
	(<-chp).base.inner.Add(1)
	fmt.Println("ch recv:", op.v)
	var garr [2]outer
	gk(&garr, 5)
	fmt.Println("gk:", garr[1].v, kept == &garr[1].inner)
}
