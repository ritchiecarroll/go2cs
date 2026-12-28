package main

import "fmt"

// Go runs the calls among a method call's arguments first, and then finds the receiver: w.part.m(f()) with a nil w runs f and
// panics. It is the same for a deferred call, for a method value and for an address beside a call.

type part struct{ n int }

func (p *part) m(int)       { fmt.Print("ran ") }
func (p *part) r(x int) int { return x + 1 }
func (p part) v(int)        { fmt.Print("ran ") }
func (p *part) vv(...int)   { fmt.Print("ran ") }

type inner struct{ part part }

type box struct {
	n    int
	part part
	in   inner
	arr  [3]part
	sl   []part
	ptr  *part
}

type outer struct{ part }
type outerPtr struct{ *part }
type deep struct{ outer }
type tail struct{ *outer }
type face interface{ m(int) }

func say(s string) int { fmt.Print(s, " "); return 1 }

func mk() *box { say("mk"); return nil }

func mkOuter() tail { say("mk"); return tail{&outer{}} }

func use(func(int), int) { fmt.Print("used ") }
func useP(*part, int)    { fmt.Print("used ") }
func drop(p **box)       { *p = nil }

var gw *box

func (w *box) method() {
	defer func() { fmt.Println("method", recover()) }()
	w.part.m(say("f"))
}

func twice(w *box) (x int) {
	defer func() { fmt.Println("twice", x, recover()) }()
	x = 5
	x = w.part.r(say("a")) + w.in.part.r(say("b"))
	return x
}

func receivers() {
	var w *box
	var o *outer
	var d *deep
	var op *outerPtr
	var i face
	var fn func(int)
	var pp **box
	var ps *[]part
	var pa *[3]part
	var loc [3]part
	s := make([]part, 3)
	k := 7

	try("field", func() { w.part.m(say("f")) })
	try("field of field", func() { w.in.part.m(say("f")) })
	try("array element", func() { w.arr[1].m(say("f")) })
	try("slice element", func() { w.sl[1].m(say("f")) })
	try("pointer field", func() { w.ptr.m(say("f")) })
	try("promoted", func() { o.m(say("f")) })
	try("promoted deep", func() { d.m(say("f")) })
	try("promoted through pointer", func() { op.m(say("f")) })
	try("nil embedded pointer", func() { (&outerPtr{}).m(say("f")) })
	try("value below a nil embedded pointer", func() { t := tail{}; t.m(say("f")) })
	try("value method", func() { w.part.v(say("f")) })
	try("value method promoted", func() { o.v(say("f")) })
	try("nil interface", func() { i.m(say("f")) })
	try("nil func", func() { fn(say("f")) })
	try("double pointer", func() { (*pp).part.m(say("f")) })
	try("index", func() { s[k].m(say("f")) })
	try("index value method", func() { s[k].v(say("f")) })
	try("index local array", func() { loc[k].m(say("f")) })
	try("pointer to slice", func() { (*ps)[1].m(say("f")) })
	try("pointer to array", func() { pa[1].m(say("f")) })
	try("package variable", func() { gw.part.m(say("f")) })
	try("variadic", func() { w.part.vv(say("f"), say("g"), 3) })
	try("result", func() { fmt.Println(w.part.r(say("f"))) })
	try("nested", func() { w.part.m(w.in.part.r(say("f"))) })
	try("call first", func() { mk().part.m(say("f")) })
	try("receive", func() {
		c := make(chan int, 1)
		c <- 1
		defer func() { fmt.Print(len(c), " left ") }()
		w.part.m(<-c)
	})

	// a receiver that is a call runs before the arguments
	try("value of a call", func() { mkOuter().m(say("f")) })
	try("results of calls", func() { fmt.Print(mkOuter().r(say("f")), mkOuter().r(say("g")), " ") })
	try("asserted receiver", func() { any(mkOuter()).(tail).m(say("f")) })
	try("received receiver", func() {
		c := make(chan tail, 1)
		c <- mkOuter()
		(<-c).m(say(fmt.Sprint(len(c))))
	})
	try("literal receiver", func() { tail{mkOuter().outer}.m(say("f")) })

	try("defer", func() { defer w.part.m(say("f")); say("after") })
	try("defer promoted", func() { defer o.m(say("f")); say("after") })
	try("defer value method", func() { defer w.part.v(say("f")); say("after") })
	try("defer index", func() { defer s[k].m(say("f")); say("after") })
	try("defer interface", func() { defer i.m(say("f")); say("after") })
	try("defer call first", func() { defer mk().part.m(say("f")); say("after") })
	try("go", func() { go w.part.m(say("f")); say("after") })

	try("method value", func() { use(w.part.m, say("f")) })
	try("method value index", func() { use(s[k].m, say("f")) })
	try("method value interface", func() { use(i.m, say("f")) })
	try("method value of a value method", func() { use(mkPart().v, say("f")) })
	try("method value of a field of a result", func() { use(mk().part.v, say("f")) })
	try("defer value method of a result", func() { defer mkPart().v(say("f")); say("after") })
	try("address", func() { useP(&w.part, say("f")) })
	try("address index", func() { useP(&s[k], say("f")) })
	try("address pointer to array", func() { useP(&pa[1], say("f")) })
	try("address local array", func() { useP(&loc[k], say("f")) })

	try("if", func() {
		if w.part.r(say("f")) == 1 {
			say("no")
		}
	})
	try("and", func() {
		if say("x") == 1 && w.part.r(say("f")) == 1 {
			say("no")
		}
	})
	try("for", func() {
		for w.part.r(say("f")) == 1 {
			say("no")
		}
	})
	try("switch", func() {
		switch w.part.r(say("f")) {
		case 1:
			say("no")
		}
	})
	try("return", func() { _ = func() int { return w.part.r(say("f")) }() })

	(*box)(nil).method()
	(&box{}).method()
	twice(nil)
	twice(&box{})
	reached(w, &box{n: 4})
	afterMethod(nil)
	throughValue(o)
	throughStored(o)
	throughDeferred(o)
}

func mkPart() *part { say("mk"); return nil }

// throughValue calls a method that takes a value, promoted through a pointer that is a parameter.
func throughValue(o *outer) {
	defer func() { fmt.Println("value method of a parameter", recover()) }()
	o.v(say("f"))
}

// throughStored stores a method beside a call.
func throughStored(o *outer) {
	defer func() { fmt.Println("stored beside a call", recover()) }()
	f, x := o.m, say("f")
	f(x)
}

func throughDeferred(o *outer) {
	defer func() { fmt.Println("deferred value method of a parameter", recover()) }()
	defer o.v(say("f"))
}

// reached has the pointers that a statement before the call may have gone through, or not.
func reached(w, q *box) {
	try("not nil", func() {
		w.n++
		say("no")
		w.part.m(say("no"))
	})
	try("in a branch", func() {
		if q.n == 0 {
			w.n++
		}
		w.part.m(say("f"))
	})
	try("behind an and", func() {
		if w != nil && w.n > 0 {
			say("no")
		}
		w.part.m(say("f"))
	})
	try("in a loop that does not run", func() {
		for i := 0; i < 0; i++ {
			w.n++
		}
		w.part.m(say("f"))
	})
	try("behind a break", func() {
	block:
		switch {
		default:
			if q.n == 4 {
				break block
			}
			w.n++
		}
		w.part.m(say("f"))
	})
	try("behind a goto", func() {
		if q.n == 4 {
			goto end
		}
		w.n++
	end:
		w.part.m(say("f"))
	})
	try("in a case", func() {
		switch q.n {
		case 1:
			w.n++
		case 4:
			w.part.m(say("f"))
		}
	})
	try("behind a constant", func() {
		say(fmt.Sprint(len(w.arr)))
		for range w.arr {
			say("no")
			break
		}
		w.part.m(say("f"))
	})
	try("behind a range target", func() {
		for w.n = range []int{} {
			say("no")
		}
		w.part.m(say("f"))
	})
	try("in a func literal", func() {
		f := func() { w.n++ }
		w.part.m(say("f"))
		f()
	})
	try("assigned after", func() {
		x := &box{}
		x.n++
		x = nil
		x.part.m(say("f"))
	})
	try("assigned in a loop", func() {
		x := &box{}
		for i := 0; i < 2; i++ {
			x.n++
			x.part.m(say("f"))
			x = nil
		}
	})
	try("assigned through a pointer", func() {
		x := &box{}
		x.n++
		drop(&x)
		x.part.m(say("f"))
	})
	try("new value", func() {
		x := &box{}
		x.part.m(say("f"))
		y := new(box)
		y.in.part.m(say("g"))
	})
	try("used before", func() {
		q.n++
		q.part.m(say("f"))
		q.arr[1].m(q.in.part.r(say("g")))
	})
}

func (w *box) ok() { say("ok") }

// afterMethod calls a method that a nil pointer reaches, which says nothing of the pointer.
func afterMethod(w *box) {
	defer func() { fmt.Println("after a method", recover()) }()
	w.ok()
	w.part.m(say("f"))
}
