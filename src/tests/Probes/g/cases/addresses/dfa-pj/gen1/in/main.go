package main

import (
	"fmt"

	"pj/lib"
)

type Outer struct{ *lib.EI }

func deferHop(mo map[string]*Outer) {
	defer mo["a"].In.S.Inc()
	mo["a"].EI = &lib.EI{}
}

var kept []*Outer

func keep(o *Outer) { kept = append(kept, o) }

func main() {
	o := Outer{&lib.EI{}}
	keep(&o)
	old := o.EI
	p := &o.In.S
	o.EI = &lib.EI{}
	p.Inc()
	fmt.Println("addr", old.In.S.N, o.In.S.N)

	mo := map[string]*Outer{"a": {&lib.EI{}}}
	first := mo["a"].EI
	deferHop(mo)
	fmt.Println("defer", first.In.S.N, mo["a"].In.S.N)

	q := Outer{&lib.EI{}}
	keep(&q)
	qold := q.EI
	f := q.In.S.Inc
	q.EI = &lib.EI{}
	f()
	fmt.Println("method value", qold.In.S.N, q.In.S.N)
}
