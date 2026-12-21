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

// The follow-ups: a by-value parameter written through an element in place keeps the caller's array as it was, a
// local copy written that way keeps the original, an element address through two type parameters and a deferred
// element method inside a func literal reach the array itself.
func followSet[A ~[2]outer](a A, v int) int { a[0].v = v; return a[0].v }

func followDeep[A ~[2]outer](a A, v int) int {
	a[1].base.inner.v += v
	return a[1].base.inner.v
}

func followInc[A ~[2]outer](a A) int {
	a[0].v++
	return a[0].v
}

func followMeth[A ~[2]outer](a A, v int) int {
	a[0].Add(v)
	return a[0].v
}

func followRange[A ~[2]outer](a A, v int) int {
	for i := range a {
		a[i].v = v
	}
	return a[0].v + a[1].v
}

func followNested[A ~[2]B, B ~[3]int](a A, v int) int {
	a[1][2] = v
	return a[1][2]
}

func followLit[A ~[2]outer](ps A, v int) int {
	got := 0
	f := func(a A) { a[0].v = v; got = a[0].v }
	f(ps)
	return got
}

func followLocal[A ~[2]outer](a A, v int) (int, int) {
	b := a
	b[0].v = v
	return a[0].v, b[0].v
}

func followTwo[A ~[2]B, B ~[3]int](v int) int {
	var a A
	p := &a[1][2]
	*p = v
	return a[1][2]
}

func followDeferLocal[A ~[2]outer](v int) int {
	var a A
	func() { defer a[0].Add(v) }()
	return a[0].v
}

func followDeferNamed[A ~[2]outer](v int) (a A) {
	func() { defer a[0].Add(v) }()
	return
}

func recvLocal[A ~[2]outer](v int) int {
	var a A
	a[0].Add(v)
	a[1].base.inner.Add(v + 1)
	return a[0].v*100 + a[1].v
}

func recvRange[A ~[2]outer](v int) int {
	var a A
	for i := range a {
		a[i].Add(v + i)
	}
	return a[0].v*100 + a[1].v
}

func recvClosure[A ~[2]outer](v int) int {
	var a A
	f := func() { a[0].Add(v) }
	f()
	f()
	return a[0].v
}

// An assignment to a type parameter's array copies INTO the row or the array, so an address or a slice taken from it
// beforehand still names it.
func assignRow[A ~[2]B, B ~[3]int](v int) int {
	var a A
	var z B
	p := &a[1][2]
	a[1] = z
	*p = v
	return a[1][2]
}

func assignLit[A ~[2]B, B ~[3]int](v int) int {
	var a A
	p := &a[1][2]
	a[1] = B{}
	*p = v
	return a[1][2]
}

func assignSwap[A ~[2]B, B ~[3]int](v int) (int, A) {
	var a A
	a[0][0], a[1][0] = 1, 2
	p := &a[1][2]
	a[1], a[0] = a[0], a[1]
	*p = v
	return a[1][2], a
}

func assignSlice[A ~[2]B, B ~[3]int](v int) int {
	var a A
	var z B
	s := a[1][:]
	a[1] = z
	s[2] = v
	return a[1][2]
}

func assignAdd[A ~[2]B, B ~[3]int](v int) int {
	var a A
	var z B
	z[2] = 700
	p := &a[1][2]
	a[1] = z
	*p += v
	return a[1][2]
}

func assignWhole[A ~[2]outer](v int) int {
	var a, z A
	p := &a[1].v
	a = z
	*p = v
	return a[1].v
}

func assignConcrete(v int) int {
	var a [2][3]int
	var z [3]int
	p := &a[1][2]
	a[1] = z
	*p = v
	return a[1][2]
}

type row3 [3]int
type rows2 [2]row3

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
	var fa [2]outer
	fmt.Println("follow set:", followSet(fa, 31), fa[0].v)
	fmt.Println("follow deep:", followDeep(fa, 32), fa[1].v)
	fmt.Println("follow inc:", followInc(fa), fa[0].v)
	fmt.Println("follow method:", followMeth(fa, 34), fa[0].v)
	fmt.Println("follow range:", followRange(fa, 35), fa[0].v, fa[1].v)
	var fn [2][3]int
	fmt.Println("follow nested:", followNested(fn, 36), fn[1][2])
	fmt.Println("follow literal:", followLit(fa, 37), fa[0].v)
	fmt.Println(followLocal(fa, 38))
	fmt.Println("follow two:", followTwo[[2][3]int](39))
	fmt.Println("follow defer local:", followDeferLocal[[2]outer](40))
	fmt.Println("follow defer named:", followDeferNamed[[2]outer](41)[0].v)
	fmt.Println("promoted receiver:", recvLocal[[2]outer](1), recvRange[[2]outer](5), recvClosure[[2]outer](6))
	fmt.Println("assign row:", assignRow[[2][3]int](4), assignRow[rows2](42))
	fmt.Println("assign literal:", assignLit[[2][3]int](5))
	fmt.Println(assignSwap[[2][3]int](6))
	fmt.Println(assignSwap[rows2](61))
	fmt.Println("assign slice:", assignSlice[[2][3]int](7))
	fmt.Println("assign add:", assignAdd[[2][3]int](407))
	fmt.Println("assign whole:", assignWhole[[2]outer](8))
	fmt.Println("assign concrete:", assignConcrete(9))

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
