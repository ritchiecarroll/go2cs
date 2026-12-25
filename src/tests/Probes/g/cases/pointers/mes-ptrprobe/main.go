package main

import "fmt"

type A struct {
	B   B
	Tag int
}

type B struct {
	M map[string]A
	N map[chan A]int
}

var k = make(chan A)

func newB() B { return B{M: map[string]A{}, N: map[chan A]int{k: 1}} }

// 1. pointer receiver
func (b *B) pr() { b.M["pr"] = A{Tag: 1}; b.N[k]++ }

// 2. pointer param, value alias
func pp(p *B) { p.M["pp"] = A{Tag: 2}; p.N[k] += 2 }

// 3. pointer param a func literal repoints (reads through its box)
func pq(p *B) {
	q := p
	f := func() { p = q }
	p.M["pq"] = A{Tag: 3}
	f()
}

// 4. pointer param also passed on as a pointer
func ps(p *B) { p.M["ps"] = A{Tag: 4}; pp(p) }

// 5. explicit deref of a param
func pd(p *B) { (*p).M["pd"] = A{Tag: 5} }

// 6. pointer receiver passed on
func (b *B) pr2() { b.M["pr2"] = A{Tag: 6}; pp(b) }

// 7. pointer param compared with nil before use
func pn(p *B) {
	if p == nil {
		return
	}
	p.M["pn"] = A{Tag: 7}
}

// 8. a pointer param captured by a closure
func pc(p *B) {
	f := func() { p.M["pc"] = A{Tag: 8}; p.N[k]++ }
	f()
}

// 9. a named pointer result
func pr3(src *B) (p *B) {
	p = src
	p.M["pr3"] = A{Tag: 9}
	return
}

// 10. a pointer param whose own address is taken
func pa(p *B) {
	pp2 := &p
	(*pp2).M["pa"] = A{Tag: 10}
	p.M["pa2"] = A{Tag: 10}
}

func main() {
	b := newB()
	pc(&b)
	pr3(&b)
	pa(&b)
	func(q *B) { q.M["fl"] = A{Tag: 11}; q.N[k] += 3 }(&b)
	get := func() *B { return &b }
	get().M["call"] = A{Tag: 12}
	b.pr()
	pp(&b)
	pq(&b)
	ps(&b)
	pd(&b)
	b.pr2()
	pn(&b)
	pn(nil)
	fmt.Println(len(b.M), b.N[k])
}
