package main

import "fmt"

type inner struct{ v int }

func (i *inner) bump()  { i.v++ }
func (i inner) get() int { return i.v }

type node struct {
	v   int
	in  inner
	arr [3]int
	s   []int
	nx  *node
	pin *inner
}

func (n *node) incr() { n.v++ }

type NodePtr *node

type PT = NodePtr

func incr(p *int) { *p++ }

func fAddr[P ~*node](p P) *int        { return &(*p).v }
func fSelf[P ~*node](p P) *node       { return &*p }
func fNested[P ~*node](p P) *int      { return &(*p).in.v }
func fInner[P ~*node](p P) *inner     { return &(*p).in }
func fArrElem[P ~*node](p P) *int     { return &(*p).arr[1] }
func fArr[P ~*node](p P) *[3]int      { return &(*p).arr }
func fSliceElem[P ~*node](p P) *int   { return &(*p).s[0] }
func fThroughPtr[P ~*node](p P) *int  { return &(*p).nx.v }
func fPin[P ~*node](p P) *int         { return &(*p).pin.v }
func fSliceOfArr[P ~*node](p P) []int { return (*p).arr[:] }
func mPtrRecv[P ~*node](p P)          { (*p).incr() }
func mInnerRecv[P ~*node](p P)        { (*p).in.bump() }
func mInnerGet[P ~*node](p P) int     { return (*p).in.get() }
func wInc[P ~*node](p P)              { (*p).v++ }
func wAdd[P ~*node](p P)              { (*p).v += 5 }
func wNested[P ~*node](p P)           { (*p).in.v = 50 }
func wArr[P ~*node](p P)              { (*p).arr[2] = 60 }
func wRange[P ~*node](p P) {
	for i := range (*p).arr {
		(*p).arr[i] += i
	}
}
func wClosure[P ~*node](p P)       { func() { (*p).v = 90 }() }
func wDefer[P ~*node](p P)         { defer incr(&(*p).v) }
func wLocal[P ~*node](p P) *int    { q := p; return &(*q).v }
func wLocalVar[P ~*node](p P) *int { x := &(*p).v; *x += 100; return x }
func wSlice[P ~*node](ps []P) *int { return &(*ps[0]).v }
func ident[P ~*node](p P) P        { return p }
func wCall[P ~*node](p P) *int     { return &(*ident(p)).v }
func wWhole[P ~*node](p P, n node) { *p = n }
func rWhole[P ~*node](p P) node    { return *p }
func mval[P ~*node](p P) func()    { return (*p).incr }
func swap[P ~*node](p, q P)        { *p, *q = *q, *p }
func nilAddr[P ~*node](p P) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = "panic"
		}
	}()
	x := &(*p).v
	_ = x
	return "no panic"
}
func nilSelf[P ~*node](p P) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = "panic"
		}
	}()
	x := &*p
	return fmt.Sprint(x == nil)
}

func main() {
	n := &node{v: 1, s: []int{7}, nx: &node{v: 2}, pin: &inner{v: 3}}
	p := PT(n)
	*fAddr(p) = 10
	fmt.Println(n.v, fSelf(p) == n)
	*fNested(p) = 20
	fInner(p).v++
	fmt.Println(n.in.v)
	*fArrElem(p) = 30
	fArr(p)[0] = 31
	fmt.Println(n.arr)
	*fSliceElem(p) = 40
	*fThroughPtr(p) = 41
	*fPin(p) = 42
	fmt.Println(n.s, n.nx.v, n.pin.v)
	fSliceOfArr(p)[2] = 43
	fmt.Println(n.arr)
	mPtrRecv(p)
	mInnerRecv(p)
	fmt.Println(n.v, n.in.v, mInnerGet(p))
	wInc(p)
	wAdd(p)
	wNested(p)
	wArr(p)
	fmt.Println(n.v, n.in.v, n.arr)
	wRange(p)
	fmt.Println(n.arr)
	wClosure(p)
	fmt.Println(n.v)
	wDefer(p)
	fmt.Println(n.v)
	*wLocal(p) = 92
	fmt.Println(n.v)
	x := wLocalVar(p)
	*x++
	fmt.Println(n.v)
	*wSlice([]PT{p}) = 200
	fmt.Println(n.v)
	*wCall(p) = 201
	fmt.Println(n.v)
	m := &node{v: 300}
	swap(p, PT(m))
	fmt.Println(n.v, m.v)
	wWhole(p, node{v: 400})
	fmt.Println(n.v, rWhole(p).v, n.s == nil)
	f := mval(p)
	f()
	f()
	fmt.Println(n.v)
	fmt.Println(nilAddr(PT(nil)), nilSelf(PT(nil)), nilAddr(p), nilSelf(p))
}
