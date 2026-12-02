package main

import (
	"fmt"

	"go2cs/probe/lib"
)

type Outer struct{ *lib.EI }

// The embedded pointer comes from another package and is replaced after the defer statement.
func deferReplaced(mo map[string]*Outer) (old *lib.EI) {
	old = mo["a"].EI
	defer mo["a"].In.Inc()
	mo["a"].EI = &lib.EI{}
	return old
}

// The same for a method value.
func valueReplaced(mo map[string]*Outer) (old *lib.EI) {
	old = mo["a"].EI
	f := mo["a"].In.Inc
	mo["a"].EI = &lib.EI{}
	f()
	return old
}

// An address through the hop, kept across the replacement.
func addrReplaced(o *Outer) (old *lib.EI) {
	old = o.EI
	p := &o.In.S
	o.EI = &lib.EI{}
	p.Inc()
	return old
}

func main() {
	m := map[string]*Outer{"a": {&lib.EI{}}}
	old := deferReplaced(m)
	fmt.Println("defer", old.In.N, m["a"].In.N)
	old = valueReplaced(m)
	fmt.Println("value", old.In.N, m["a"].In.N)
	o := &Outer{&lib.EI{}}
	old = addrReplaced(o)
	fmt.Println("addr", old.In.N, o.In.N)
}
