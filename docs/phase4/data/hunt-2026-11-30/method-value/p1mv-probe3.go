package main

import "fmt"

type N int

func (n N) Get() int      { return int(n) }
func (n N) Add(d int) int { return int(n) + d }

type C struct {
	n  int
	nn N
}

func (c C) Get() int { return c.n }

type H struct{ f func() int }

var early = late.Get
var late = C{n: 3}

var earlyIdx = lates[1].Get
var lates = []C{{n: 5}, {n: 6}}

var g = C{n: 1}
var gn N = 1
var fn = func() func() int { return g.Get }
var fnIdx = func() func() int { return lates[0].Get }
var fnN = func() func() int { return gn.Get }
var hh = H{f: g.Get}
var table = []func() int{lates[0].Get, lates[1].Get}
var tm = map[string]func() int{"a": lates[0].Get}
var sum = twice(lates[0].Get)
var cond = g.n > 0 && twice(lates[1].Get) > 0
var pn = gn.Get
var calls int

func mk() C { calls++; return C{n: calls} }

var pmk = mk().Get

func twice(f func() int) int { return f() + f() }

func byParam(n N) func() int { f := n.Get; n = 9; return f }

func byResult() (n N, f func() int) { n = 4; f = n.Get; n = 9; return }

func main() {
	fmt.Println(early(), earlyIdx())
	g.n = 7
	lates[0].n = 8
	gn = 2
	fmt.Println(fn()(), fnIdx()(), fnN()(), hh.f(), table[0](), tm["a"](), sum, cond, pn(), pmk(), pmk(), calls)

	n := N(1)
	p := &n
	f := n.Get
	fa := n.Add
	*p = 2
	fmt.Println(f(), fa(1))

	c := C{nn: 1}
	ff := c.nn.Get
	c.nn = 2
	fmt.Println(ff())

	cl := func() func() int { q := n.Get; n = 5; return q }
	fmt.Println(cl()(), n)

	for i := N(0); i < 2; i++ {
		q := i.Get
		i += 0
		defer func() { fmt.Println(q()) }()
	}
	var fs []func() int
	for _, v := range []N{7, 8} {
		fs = append(fs, v.Get)
		v = 0
	}
	fmt.Println(fs[0](), fs[1]())
	fmt.Println(byParam(3)())
	_, rf := byResult()
	fmt.Println(rf())

	ch := make(chan int, 1)
	m := N(6)
	go func(g func() int) { ch <- g() }(m.Get)
	m = 0
	fmt.Println(<-ch)
}
