package main

import "time"

// A read whose value nothing uses, in optimized code. A Release build of go2cs 1.26.12.1 printed "hot empty steps 1
// recovered: <nil>" here, and so did its native AOT build. The loop makes the runtime optimize the two functions. A
// Debug build does not optimize, so there the lines were right.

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
