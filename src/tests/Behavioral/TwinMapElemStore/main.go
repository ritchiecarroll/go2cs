// A WRITE to an element of a map field go2cs stores as a LAYOUT TWIN (O2a): an element store, a compound assignment
// and ++/-- on an element, over each base Go allows: a local, a pointer (implicit and explicit), a nested field, a
// range variable, a function result, an array and a slice element, value and pointer receivers, a package variable, a
// map of pointers and pointer parameters. The twin field is a by-value property over a struct map, so each write binds
// to the field's ref door. Sections 9 and 10 hold the must-not-fire controls, which keep their emission.
package main

import (
	"fmt"
	"sort"
)

type A struct {
	B   B
	Tag int
}

// B closes A -> B -> map[string]A through M's VALUE, and A -> B -> map[chan A]int through N's KEY: both are twins. A
// compound assignment needs a numeric element, so a twin map reaches one only through a cycle-closing key.
type B struct {
	M map[string]A
	N map[chan A]int
	L []A
}

var k = make(chan A)

type H struct {
	B B
}

// E embeds B: its twins are PROMOTED (a ref accessor), the shape O2a's own row stores through.
type E struct {
	B
}

// DB is defined over B: since twin-forward, its forward is a ref through the storage.
type DB B

func newB() B { return B{M: map[string]A{}, N: map[chan A]int{k: 10}} }

var gb = newB()

func (b B) valueRecv()    { b.N[k]++; b.M["v"] = A{Tag: 1} }
func (b *B) pointerRecv() { b.N[k] += 2; b.M["p"] = A{Tag: 2} }

// Pointer parameters: an entry alias, a read through the box (a func literal repoints the parameter), and a capture
// by a closure.
func ptrParam(p *B) { p.M["q"] = A{Tag: 15}; p.N[k] += 2 }

func ptrRepointed(p *B) {
	q := p
	f := func() { p = q }
	p.M["r"] = A{Tag: 16}
	f()
}

func ptrCaptured(p *B) {
	f := func() { p.M["s"] = A{Tag: 17}; p.N[k]++ }
	f()
}

// Must not fire: a named pointer result, and a parameter whose own address is taken (both stay boxes).
func ptrResult(src *B) (p *B) {
	p = src
	p.M["t"] = A{Tag: 18}
	return
}

func ptrAddressed(p *B) {
	pp := &p
	(*pp).M["u"] = A{Tag: 19}
	p.N[k]--
}

func show(label string, b B) {
	keys := make([]string, 0, len(b.M))
	for k := range b.M {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Println(label, keys, b.N[k])
}

func main() {
	// 1. local
	b := newB()
	b.M["a"] = A{Tag: 1}
	b.N[k] += 5
	b.N[k]++
	b.N[k] -= 2
	b.N[k]--
	b.N[k] *= 3
	show("local:", b)

	// 2. pointer deref, implicit and explicit
	p := &b
	p.M["b"] = A{Tag: 2}
	p.N[k] += 1
	p.N[k]++
	(*p).M["c"] = A{Tag: 3}
	(*p).N[k]--
	show("pointer:", b)

	// 3. nested selector: a struct field, and through a pointer to the outer struct
	var h H
	h.B = newB()
	h.B.M["d"] = A{Tag: 4}
	h.B.N[k] += 7
	h.B.N[k]++
	ph := &h
	ph.B.M["e"] = A{Tag: 5}
	ph.B.N[k]--
	show("nested:", h.B)

	// 4. range variable (a copy of the struct; the map is shared)
	list := []B{newB(), newB()}
	for _, e := range list {
		e.M["f"] = A{Tag: 6}
		e.N[k] += 1
		e.N[k]++
	}
	show("range:", list[1])
	// Control: a store through the range variable (a copy of the element) lands in the element's own map.
	fmt.Println("range read back:", list[0].M["f"].Tag, list[1].M["f"].Tag, list[0].N[k], list[1].N[k])

	// 5. function result (not addressable; a map index is still assignable)
	newB().M["g"] = A{Tag: 7}
	newB().N[k]++
	get := func() B { return gb }
	get().M["g"] = A{Tag: 7}
	get().N[k] += 4
	get().N[k]++
	show("result:", gb)

	// 6. a field of an array element, and of a slice element
	var arr [2]B
	arr[0] = newB()
	arr[0].M["h"] = A{Tag: 8}
	arr[0].N[k] += 2
	arr[0].N[k]++
	show("array:", arr[0])
	list[0].M["i"] = A{Tag: 9}
	list[0].N[k]--
	show("slice:", list[0])

	// 7. receivers: a value receiver is a local copy, a pointer receiver a deref
	r := newB()
	r.valueRecv()
	r.pointerRecv()
	show("recv:", r)

	// 8. a package variable and a map of structs holding the twin
	gb.M["j"] = A{Tag: 10}
	gb.N[k]--
	show("global:", gb)
	byName := map[string]*B{"x": &b}
	byName["x"].M["k"] = A{Tag: 11}
	byName["x"].N[k]++
	show("map of ptr:", b)

	// 9. must-not-fire controls, which keep their emission: a promoted twin (a ref accessor), the defined type (its
	// forward is a ref), and the defined type through a pointer (Indirect).
	var e E
	e.B = newB()
	e.M["l"] = A{Tag: 12}
	e.N[k]++
	show("promoted:", e.B)
	d := DB(newB())
	d.M["m"] = A{Tag: 13}
	d.N[k] += 3
	pd := &d
	pd.M["n"] = A{Tag: 14}
	pd.N[k]--
	show("defined:", B(d))

	// 10. pointer parameters (functions above), then two more must-not-fire controls: a func literal's own pointer
	// parameter and a call returning a pointer (both boxes).
	pb := newB()
	ptrParam(&pb)
	ptrRepointed(&pb)
	ptrCaptured(&pb)
	ptrResult(&pb)
	ptrAddressed(&pb)
	func(q *B) { q.M["v"] = A{Tag: 20}; q.N[k] += 3 }(&pb)
	getp := func() *B { return &pb }
	getp().M["w"] = A{Tag: 21}
	show("params:", pb)
}
