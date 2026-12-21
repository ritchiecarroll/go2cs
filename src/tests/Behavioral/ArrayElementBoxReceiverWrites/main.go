// A pointer method reached through a field of an array element writes the element, two fields down and
// through a type parameter's array alike. Before the array-element cure each line below wrote a copy.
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

type deep outer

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

func coreKeep[A ~[2]outer](p *A, v int) { (*p)[1].base.inner.Keep(v) }

func coreElem[A ~[2]outer](p *A) *outer { return &(*p)[1] }

func corePtrKeep[P ~*[2]outer](p P, v int) { (*p)[1].base.inner.Keep(v) }

func corePtrTwin[P ~*[2]outer](p P, v int) { p[1].base.inner.Keep(v) }

func corePtrAddr[P ~*[2]outer](p P, v int) {
	q := &p[0].base.inner
	q.v = v
}

func coreLocal[A ~[2]outer](v int) (int, bool, int, int) {
	var a A
	a[1].base.inner.Keep(v)
	k := kept == &a[1].inner
	q := &a[0].base.inner
	q.v = v + 1
	f := a[1].base.inner.Set
	f(v + 3)
	return a[1].v, k, a[0].v, a[1].v
}

func coreDefer[A ~[2]outer](p *A, v int) {
	defer (*p)[1].base.inner.Set(v)
}

// The element's address is the array's FIRST use: nothing earlier boxes the array.
func coreFirstAddr[A ~[2]outer](v int) int {
	var a A
	q := &a[0].base.inner
	q.v = v
	return a[0].v
}

func coreFirstElem[A ~[2]outer](v int) int {
	var a A
	e := &a[1]
	e.v = v
	return a[1].v
}

func coreFirstLeaf[A ~[2]outer](v int) int {
	var a A
	p := &a[0].base.inner.v
	*p = v
	return a[0].v
}

func coreFirstRange[A ~[2]outer](v int) int {
	var a A
	for i := range 2 {
		q := &a[i].base.inner
		q.v = v + i
	}
	return a[0].v + a[1].v
}

func coreFirstNamed[A ~[2]outer](v int) (a A) {
	q := &a[1].base.inner
	q.v = v
	return
}

// A copy has its own storage: a write through its element's address leaves the original alone.
func coreFirstCopy[A ~[2]outer](v int) (int, int, bool) {
	var a A
	a[1].v = 1
	b := a
	q := &b[1].inner
	q.v = v
	return a[1].v, b[1].v, q == &b[1].inner
}

// A parameter is the callee's own copy: the write reaches it and not the caller's array.
func coreParam[A ~[2]outer](a A, v int) int {
	q := &a[0].base.inner
	q.v = v
	return a[0].v
}

type NP *[2]outer

func main() {
	ah := &arrs{}
	ah.wsh[1].shard.mu.Lock()
	fmt.Println("lock two down:", !ah.wsh[1].shard.mu.TryLock())
	ah.arr[1].base.inner.Keep(1)
	fmt.Println("keep two down:", ah.arr[1].v, kept == &ah.arr[1].inner)
	ah.arr[1].base.Keep(2)
	fmt.Println("promoted keep:", ah.arr[1].v)
	f := ah.arr[0].base.inner.Keep
	f(4)
	fmt.Println("method value:", ah.arr[0].v)
	ah.lockIn(0)
	fmt.Println("lock in method:", !ah.wsh[0].shard.mu.TryLock())
	explicitKeep(ah, 7)
	fmt.Println("explicit keep:", ah.arr[1].v)
	ah.hs[1].arr[2].base.inner.Add(15)
	fmt.Println("two arrays:", ah.hs[1].arr[2].v)
	ahp := &[2]holder{}
	(*ahp)[1].arr[2].inner.Add(15)
	fmt.Println("pointer to array:", ahp[1].arr[2].v)

	chp := make(chan *outer, 1)
	op := &outer{}
	chp <- op
	(<-chp).base.inner.Add(1)
	fmt.Println("received pointer:", op.v)
	chp <- op
	(*<-chp).base.inner.Keep(8)
	fmt.Println("received pointer, dereferenced:", op.v, kept == &op.inner)
	chd := make(chan *deep, 1)
	dp := &deep{}
	chd <- dp
	(<-chd).base.inner.Keep(26)
	fmt.Println("received defined:", dp.v, kept == &dp.inner)
	chd <- dp
	(*<-chd).base.inner.Add(1)
	fmt.Println("received defined, dereferenced:", dp.v)
	chd <- dp
	q := &(*<-chd).base.inner
	q.Add(5)
	fmt.Println("received address:", dp.v)

	var arr [2]outer
	coreKeep(&arr, 5)
	fmt.Println("core array keep:", arr[1].v, kept == &arr[1].inner)
	coreElem(&arr).base.inner.Add(1)
	fmt.Println("core array element:", arr[1].v)
	corePtrKeep(&arr, 11)
	fmt.Println("core pointer keep:", arr[1].v, kept == &arr[1].inner)
	var np NP = &arr
	corePtrTwin(np, 12)
	fmt.Println("core pointer twin:", arr[1].v)
	corePtrAddr(np, 13)
	fmt.Println("core pointer address:", arr[0].v)
	a1, k, a0, a1b := coreLocal[[2]outer](1)
	fmt.Println("core local:", a1, k, a0, a1b)
	coreDefer(&arr, 14)
	fmt.Println("core defer:", arr[1].v)
	fmt.Println("core first address:", coreFirstAddr[[2]outer](15))
	fmt.Println("core first element:", coreFirstElem[[2]outer](16))
	fmt.Println("core first leaf:", coreFirstLeaf[[2]outer](17))
	fmt.Println("core first range:", coreFirstRange[[2]outer](18))
	fmt.Println("core first named:", coreFirstNamed[[2]outer](19)[1].v)
	fmt.Println(coreFirstCopy[[2]outer](20))
	var pa [2]outer
	fmt.Println("core param:", coreParam(pa, 21), pa[0].v)

	// controls: one field past the element, the promoted spelling, a slice element and a local array
	ah.sh[1].mu.Lock()
	fmt.Println("one field:", !ah.sh[1].mu.TryLock())
	ah2 := &arrs{}
	ah2.wsh[0].mu.Lock()
	fmt.Println("promoted:", !ah2.wsh[0].mu.TryLock())
	sl := []outer{{}, {}}
	sl[1].base.inner.Keep(9)
	fmt.Println("slice:", sl[1].v, kept == &sl[1].inner)
	var la [2]outer
	la[1].base.inner.Keep(10)
	fmt.Println("local:", la[1].v, kept == &la[1].inner)
}
