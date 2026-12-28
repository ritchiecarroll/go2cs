package main

import "fmt"

// Method values and deferred calls of an interface whose type argument is a pointer.
type chain[T chain[T]] interface {
	Is(T) bool
	Next() T
}

func sameNode[T chain[T]](x T) bool { return x.Is(x) }

type node struct{ n int }

func (s *node) Is(o *node) bool {
	if o == nil {
		return s == nil
	}
	return s == o
}

func (s *node) Next() *node                        { return &node{s.n + 1} }
func (s *node) Pick(n int, o *node) (*node, error) { return o, nil }
func (s *node) Count(o ...*node) int               { return len(o) }

type nodeEmbeds struct{ chain[*node] }

type nodeOuter struct{ *nodeEmbeds }

type nodeHolder struct{ i chain[*node] }

func (h nodeHolder) get() chain[*node] { fmt.Println("get", h.i.Next().n); return h.i }

func askNode(f func(*node) bool, s *node) bool { return f(s) }

func panicsAt(f func()) (r any) {
	defer func() { r = recover() }()
	f()
	return "none"
}

func methodValues() {
	s, t := &node{1}, &node{2}
	var w chain[*node] = s
	f := w.Is
	w = t
	fmt.Println(f(nil), f(s), f(t), w.Is(t))
	next := w.Next
	w = s
	fmt.Println(next().n, w.Next().n)
	var g func(*node) bool
	g = w.Is
	fmt.Println(g(s), askNode(w.Is, nil), askNode(w.Is, s), askNode(nodeHolder{w}.get().Is, s))
	fs := []func(*node) bool{w.Is, nodeHolder{t}.i.Is}
	for _, f := range fs {
		fmt.Println(f(s), f(nil))
	}
	ok := s.n == 1 && askNode(w.Is, s)
	fmt.Println(ok)
	defer fmt.Println("argument", askNode(w.Is, s))
	defer askNode(w.Is, nil)
	defer w.Is(nil)
	defer w.Is(s)
	done := make(chan bool)
	go func(f func(*node) bool) { done <- f(s) }(w.Is)
	fmt.Println(<-done)
	go w.Is(nil)
	defer func() { fmt.Println("literal", askNode(w.Is, s)) }()
	var none chain[*node]
	fmt.Println(panicsAt(func() { f := none.Is; f(nil) }) != "none")
	fmt.Println(panicsAt(func() { _ = none.Is }) != "none")
	fmt.Println(panicsAt(func() { defer none.Is(nil); fmt.Println("not reached") }) != "none")
	fmt.Println(sameNode(s))
	order := func(i chain[*node]) chain[*node] { fmt.Println("receiver"); return i }
	first := func() int { fmt.Println("first"); return 1 }
	fmt.Println(first(), askNode(order(w).Is, s))
	e, p := nodeEmbeds{w}, &nodeEmbeds{t}
	es, ps, pp := e.Is, p.Is, nodeOuter{p}.Next
	e.chain, p.chain = t, s
	fmt.Println(es(s), ps(t), pp().n, askNode(p.Is, s))
	defer p.Is(nil)
	fmt.Println(afterFirst().n)
	func() {
		h := nodeHolder{t}
		n := h.i.Next
		h.i = s
		fmt.Println(n().n)
	}()
}

var firstNode chain[*node] = &node{7}

var afterFirst = firstNode.Next
