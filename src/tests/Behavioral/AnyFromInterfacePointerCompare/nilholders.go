package main

import "fmt"

// The same comparison with a pointer of another type than the interface holds, with an error, in a switch, and for values
// that hold such an interface: a struct, an array, a map's key.

type ring struct{ n int }

func (r *ring) area() int { return 1 }

type fault struct{ n int }

func (f *fault) Error() string { return "fault" }

type valueFault struct{ n int }

func (f valueFault) Error() string { return "value fault" }

type drawing struct {
	s shape
	n int
}

type outer struct {
	d drawing
	e error
}

type namedPair [2]shape

var noFault *fault
var sentinel = &fault{1}

func fail(how int) error {
	switch how {
	case 0:
		return nil
	case 1:
		return noFault
	}
	return sentinel
}

func same[T comparable](a, b T) bool    { return a == b }
func holds(err error, want *fault) bool { return err == error(want) }
func pick(s shape) string {
	var noRing *ring
	switch s {
	case noRing:
		return "nil ring"
	case noSquare:
		return "nil square"
	case nil:
		return "nil"
	default:
		return "other"
	}
}

func nilPointerHolders() {
	var noRing *ring
	var i shape
	fmt.Println("other type", i == noRing, i != noRing)
	i = noSquare
	fmt.Println("other type held", i == noRing, i != noRing, i == noSquare, i != noSquare)
	i = &sq{1}
	fmt.Println("live held", i == noRing, i == noSquare, noSquare != i)

	fmt.Println("switch", pick(nil), pick(noSquare), pick(noRing), pick(&sq{}))

	for how := 0; how < 3; how++ {
		err := fail(how)
		fmt.Println("error", how, err == noFault, err != noFault, noFault == err, err == sentinel, err == nil)
		var vf *valueFault
		fmt.Println("error value type", how, err == vf, vf != err)
		fmt.Println("generic", how, holds(err, noFault), same[error](err, noFault), same[shape](i, noSquare))
	}

	var d drawing
	fmt.Println("struct", d == drawing{s: noSquare}, d == drawing{}, drawing{s: noSquare} == drawing{s: noSquare}, drawing{s: noSquare} == drawing{s: noRing})
	d.s = noSquare
	fmt.Println("struct assigned", d == drawing{s: noSquare}, d != drawing{}, d.s == noSquare, d.s == noRing)
	o := outer{d: d, e: noFault}
	fmt.Println("nested", o == outer{d: d, e: noFault}, o == outer{d: d}, o == outer{e: noFault}, o.d.s == noSquare, o.e == noFault)

	var a [2]shape
	b := [2]shape{noSquare, nil}
	fmt.Println("array", a == b, a != b, b == [2]shape{noSquare}, b == [2]shape{noRing}, b[0] == noSquare, a[0] == noSquare)
	a[0] = noSquare
	fmt.Println("array assigned", a == b)
	var np namedPair
	fmt.Println("named array", np == namedPair{noSquare}, np == namedPair{})

	m := map[shape]string{nil: "nil", noSquare: "square"}
	fmt.Println("key", len(m), m[nil], m[noSquare], m[noRing] == "", m[shape(noSquare)])
	m[noRing] = "ring"
	delete(m, noSquare)
	_, ok := m[noSquare]
	fmt.Println("key deleted", len(m), ok, m[nil], m[noRing])
	ma := map[any]int{nil: 1, noSquare: 2}
	ma[noRing] = 3
	fmt.Println("any key", len(ma), ma[nil], ma[noSquare], ma[noRing])
	ms := map[drawing]int{{}: 1, {s: noSquare}: 2}
	fmt.Println("struct key", len(ms), ms[drawing{}], ms[drawing{s: noSquare}], ms[drawing{s: noRing}])
	for k := range map[shape]int{noSquare: 1} {
		fmt.Println("range key", k == noSquare, k == noRing, k == nil)
	}

	var e any
	fmt.Println("any other type", e == noRing, e != noRing)
	e = noSquare
	fmt.Println("any held", e == noRing, e == noSquare, e == i, e != nil)
	switch e {
	case noRing:
		fmt.Println("any switch ring")
	case noSquare:
		fmt.Println("any switch square")
	}

	p := noSquare
	pp := &p
	var ip shape
	fmt.Println("through a pointer", ip == *pp, *pp != ip)
	f := func() (*sq, shape) { return nil, nil }
	q, r := f()
	fmt.Println("results", r == q, q != r)
	if err := fail(0); err == noFault || err != nil {
		fmt.Println("wrong")
	}
	func(q *sq, s shape) { fmt.Println("parameters", s == q, q == s) }(nil, nil)
	ch := make(chan shape, 2)
	ch <- noSquare
	ch <- nil
	fmt.Println("receive", <-ch == noSquare, <-ch == noSquare)
	var sp struct{ q *sq }
	fmt.Println("field", ip == sp.q, ip != (&sp).q)
	fmt.Println("assertion", i.(*sq) == noSquare, shape(noSquare).(*sq) == noSquare, shape(noSquare) == any(noSquare).(*sq))
}
