package main

import "time"

// A read whose value nothing uses, in an optimized build. A Release build with go2cs 1.26.12.1 printed "hot empty steps 1
// recovered: <nil>" here: the C# compiler wrote no load for `switch n.v { }`, so nothing the runtime does could bring the
// panic back. A Debug build kept the load. The loop is there so that code the runtime has optimized again runs too.

func hotEmpty(n *node) {
	switch n.v {
	}
	steps++
}

func (n *node) hotMethod() {
	switch n.w {
	}
	steps++
}

func hot() {
	n := &node{v: 1, w: 2}
	for i := 0; i < 20; i++ {
		for j := 0; j < 20000; j++ {
			hotEmpty(n)
			n.hotMethod()
		}
		time.Sleep(20 * time.Millisecond)
	}
	try("hot empty", func() { hotEmpty(nil) })
	try("hot method", func() { (*node)(nil).hotMethod() })
}
