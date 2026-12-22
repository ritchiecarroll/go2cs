// CrossPackagePointerEmbedHop: a field promoted through an embedded pointer to another package's struct is that
// pointee's field when its address, a method value or a deferred call is taken. A later replacement of the embedded
// pointer does not move it. go2cs-gen's promoted accessor for a cross-package pointer embed was the plain
// `ref instance.EI.Value.In`, which runs the hop at each use, so each of the three followed the replacement.
package main

import (
	"fmt"

	"CrossPackagePointerEmbedHop/hoplib"
)

type Outer struct{ *hoplib.EI }

// Handler embeds by value a struct of the other package that holds the pointer.
type Handler struct{ hoplib.Session }

var kept []*Outer

// keep takes o's address, so o lives in a box and its field references root there.
func keep(o *Outer) { kept = append(kept, o) }

func deferHop(mo map[string]*Outer) {
	defer mo["a"].In.S.Inc()
	mo["a"].EI = &hoplib.EI{}
}

func main() {
	o := Outer{&hoplib.EI{}}
	keep(&o)
	old := o.EI
	p := &o.In.S
	o.EI = &hoplib.EI{}
	p.Inc()
	fmt.Println("address", old.In.S.N, o.In.S.N)

	mo := map[string]*Outer{"a": {&hoplib.EI{}}}
	first := mo["a"].EI
	deferHop(mo)
	fmt.Println("defer", first.In.S.N, mo["a"].In.S.N)

	q := Outer{&hoplib.EI{}}
	keep(&q)
	qold := q.EI
	f := q.In.S.Inc
	q.EI = &hoplib.EI{}
	f()
	fmt.Println("method value", qold.In.S.N, q.In.S.N)

	h := &Handler{hoplib.Session{EI: &hoplib.EI{}}}
	hold := h.EI
	hp := &h.In.S
	hf := h.In.S.Inc
	h.EI = &hoplib.EI{}
	hp.Inc()
	hf()
	fmt.Println("value embed", hold.In.S.N, h.In.S.N, hp == &hold.In.S)
}
