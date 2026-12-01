package main

import "fmt"

// A value receiver that holds an array is copied when the method value is evaluated, arrays included: through a
// pointer embed (the copy is the embedded value, so its own array decides), in a package-level initializer, and at
// a defer statement.

type AC struct{ arr [2]int }

func (c AC) First() int { return c.arr[0] }

func (c AC) show(label string) { fmt.Println(label, c.arr[0]) }

type AW struct{ *AC }

type AV struct{ inner AC }

func (v AV) First() int { return v.inner.arr[0] }

var acs = []AC{{[2]int{1, 0}}}
var acFirst = acs[0].First
var aw = AW{&AC{[2]int{2, 0}}}
var awFirst = aw.First

func deferArray() {
	s := AC{[2]int{3, 0}}
	defer s.show("defer array")
	s.arr[0] = 30
}

func arrayCopies() {
	w := AW{&AC{[2]int{4, 0}}}
	wf := w.First
	w.arr[0] = 40
	vs := []AV{{AC{[2]int{5, 0}}}}
	vf := vs[0].First
	vs[0].inner.arr[0] = 50
	acs[0].arr[0] = 10
	aw.arr[0] = 20
	fmt.Println("array copies", wf(), vf(), acFirst(), awFirst())
	deferArray()
}
