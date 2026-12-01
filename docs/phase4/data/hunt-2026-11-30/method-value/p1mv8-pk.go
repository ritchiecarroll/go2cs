package main

import "fmt"

type C struct{ n int }

func (c C) Get() int  { return c.n }
func (c *C) Inc() int { c.n++; return c.n }

func use3(a int, f func() int, b int) int { return a*10000 + f()*100 + b }
func say(s string) int                    { fmt.Println("  call", s); return 0 }

var pg C
var pm = map[int]string{101: "p"}
var pv, pok = pm[use3(0, pg.Get, pg.Inc())]

func main() {
	fmt.Println("package comma-ok", pv, pok)

	// Type switch guards.
	switch c := (C{5}); x := any(use3(0, c.Get, c.Inc())).(type) {
	case int:
		fmt.Println("guard, init declares receiver", x)
	}

	var a C
	for i := 0; i < 2; i++ {
		switch x := any(use3(i, a.Get, a.Inc())).(type) {
		case nil:
			fmt.Println("nil")
		case int:
			fmt.Println("guard in loop", x)
		default:
			fmt.Println("default")
		}
	}

	var b C
	f := func() string {
		switch x := any(use3(0, b.Get, b.Inc())).(type) {
		case int:
			return fmt.Sprint("guard in literal ", x)
		}
		return "none"
	}
	fmt.Println(f(), f())

	// Comma-ok forms.
	var g C
	var v1, ok1 = any(use3(0, g.Get, g.Inc())).(int)
	fmt.Println("var comma-ok", v1, ok1)

	if v, ok := any(use3(0, g.Get, g.Inc())).(int); ok {
		fmt.Println("if comma-ok", v)
	}

	arr := make([]int, 3)
	var ok2 bool
	arr[say("store")], ok2 = any(use3(0, g.Get, g.Inc())).(int)
	fmt.Println("assign comma-ok", arr, ok2)

	chs := []chan int{make(chan int, 4), make(chan int, 4)}
	chs[0] <- 1
	chs[0] <- 2
	chs[0] <- 9
	chs[1] <- 3
	chs[1] <- 4
	var h C
	v3, ok3 := <-chs[use3(0, h.Get, h.Inc())-101]
	fmt.Println("receive comma-ok", v3, ok3)

	// Select receives.
	var k C
	select {
	case v, ok := <-chs[use3(0, k.Get, k.Inc())-101]:
		fmt.Println("select comma-ok", v, ok)
	}

	var m C
	var got int
	select {
	case got = <-chs[use3(0, m.Get, m.Inc())-100]:
		fmt.Println("select assign", got)
	}

	var o C
	empty := make(chan int)
	select {
	case v := <-chs[use3(say("first"), o.Get, o.Inc())-101]:
		fmt.Println("select two cases, first", v, o.n)
	case v := <-[]chan int{empty, empty, empty}[use3(say("second"), o.Get, o.Inc())-202]:
		fmt.Println("select two cases, second", v)
	}

	var q C
	out := make(chan int, 1)
	select {
	case out <- use3(0, q.Get, q.Inc()):
		fmt.Println("select send", <-out)
	case v := <-[]chan int{empty, empty}[use3(0, q.Get, q.Inc())-202]:
		fmt.Println("recv", v)
	}

	var r C
	for i := 0; i < 2; i++ {
		select {
		case v := <-chs[use3(0, r.Get, r.Inc())-100*(i+1)-i]:
			fmt.Println("select in loop", v)
		default:
			fmt.Println("select in loop default", r.n)
		}
	}
}
