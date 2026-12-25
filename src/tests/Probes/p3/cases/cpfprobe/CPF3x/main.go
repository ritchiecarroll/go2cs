package main

import "fmt"

type node struct{ v int }

type NodePtr *node

type holder[P ~*node] struct {
	p P
	q *node
}

type plainHolder struct{ q *node }

func plainW(q *node) int { q.v++; return q.v }

func plainN(q *node) int {
	if q == nil {
		return -1
	}
	return q.v
}

func plainV(qs ...*node) int { return len(qs) }

func use[P ~*node](p P) int {
	if (*node)(p) == nil {
		return -1
	}
	return (*p).v
}

func useV[P ~*node](ps ...P) int {
	n := 0
	for _, p := range ps {
		n += use(p)
	}
	return n
}

func ident[P ~*node](p P) P { return p }

// a *node where P is expected
func inKeyed[P ~*node](q *node) holder[P]   { return holder[P]{p: q} }
func inMap[P ~*node](q *node) map[string]P  { m := map[string]P{"a": q}; m["b"] = q; return m }
func inArr[P ~*node](q *node) [2]P          { return [2]P{q, q} }
func inChan[P ~*node](q *node) P            { ch := make(chan P, 1); ch <- q; return <-ch }
func inMulti[P ~*node](q *node) (P, error)  { return q, nil }
func inVariadic[P ~*node](q *node) int      { return useV[P](q, q) }
func inTuple[P ~*node](q *node) (a, b P)    { a, b = q, q; return }
func inNil[P ~*node]() int                  { var q *node; return use[P](q) }
func inIndex[P ~*node](q *node) []P         { ps := make([]P, 1); ps[0] = q; return ps }
func inField[P ~*node](q *node) holder[P]   { var h holder[P]; h.p = q; return h }
func inClosure[P ~*node](q *node) func() P  { return func() P { return q } }
func inVar[P ~*node](q *node) P             { var p P = q; return p }
func inNested[P ~*node](q *node) int        { return use(ident[P](q)) }

// a P where *node is expected
func outKeyed[P ~*node](p P) plainHolder     { return plainHolder{q: p} }
func outPos[P ~*node](p P) plainHolder       { return plainHolder{p} }
func outSlice[P ~*node](p P) []*node         { qs := []*node{p}; qs = append(qs, p); return qs }
func outMap[P ~*node](p P) map[string]*node  { m := map[string]*node{"a": p}; m["b"] = p; return m }
func outChan[P ~*node](p P) *node            { ch := make(chan *node, 1); ch <- p; return <-ch }
func outMulti[P ~*node](p P) (*node, error)  { return p, nil }
func outVariadic[P ~*node](p P) int          { return plainV(p, p) }
func outTuple[P ~*node](p P) (a, b *node)    { a, b = p, p; return }
func outIndex[P ~*node](p P) []*node         { qs := make([]*node, 1); qs[0] = p; return qs }
func outField[P ~*node](p P) plainHolder     { var h plainHolder; h.q = p; return h }
func outBoth[P ~*node](p P) holder[P]        { return holder[P]{p: p, q: p} }
func outWrite[P ~*node](p P) int             { return plainW(p) }
func outNilArg[P ~*node]() int               { var p P; return plainN(p) }
func outFuncVal[P ~*node](p P) int           { f := plainN; return f(p) }
func outClosure[P ~*node](p P) func() *node  { return func() *node { return p } }
func outDefer[P ~*node](p P)                 { defer plainW(p) }
func outFromField[P ~*node](h holder[P]) *node { return h.p }
func outFromIndex[P ~*node](ps []P) *node    { return ps[0] }
func outFromCall[P ~*node](p P) *node        { return ident(p) }
func outArgField[P ~*node](h holder[P]) int  { return plainW(h.p) }
func outArgCall[P ~*node](p P) int           { return plainW(ident(p)) }
func outVarField[P ~*node](h holder[P]) int  { var q *node = h.p; q.v++; return q.v }
func outCompare[P ~*node](p P, q *node) bool { return p == q }

func main() {
	n := &node{v: 1}
	p := NodePtr(n)
	k := inKeyed[NodePtr](n)
	m := inMap[NodePtr](n)
	a := inArr[NodePtr](n)
	fmt.Println((*node)(k.p) == n, (*node)(m["a"]) == n, (*node)(m["b"]) == n, (*node)(a[1]) == n, (*node)(inChan[NodePtr](n)) == n)
	im, _ := inMulti[NodePtr](n)
	t1, t2 := inTuple[NodePtr](n)
	fmt.Println((*node)(im) == n, inVariadic[NodePtr](n), (*node)(t1) == n, (*node)(t2) == n, inNil[NodePtr]())
	fmt.Println((*node)(inIndex[NodePtr](n)[0]) == n, (*node)(inField[NodePtr](n).p) == n, (*node)(inClosure[NodePtr](n)()) == n, (*node)(inVar[NodePtr](n)) == n, inNested[NodePtr](n))

	os := outSlice(p)
	om := outMap(p)
	fmt.Println(outKeyed(p).q == n, outPos(p).q == n, len(os), os[0] == n, os[1] == n, om["a"] == n, om["b"] == n, outChan(p) == n)
	mu, _ := outMulti(p)
	o1, o2 := outTuple(p)
	ob := outBoth(p)
	fmt.Println(mu == n, outVariadic(p), o1 == n, o2 == n, outIndex(p)[0] == n, outField(p).q == n, ob.q == n, (*node)(ob.p) == n)
	fmt.Println(outWrite(p), n.v, outNilArg[NodePtr](), outFuncVal(p), outClosure(p)() == n)
	outDefer(p)
	fmt.Println(n.v, outFromField(ob) == n, outFromIndex([]NodePtr{p}) == n, outFromCall(p) == n)
	fmt.Println(outArgField(ob), outArgCall(p), outVarField(ob), n.v, outCompare(p, n), outCompare(p, &node{}))
}
