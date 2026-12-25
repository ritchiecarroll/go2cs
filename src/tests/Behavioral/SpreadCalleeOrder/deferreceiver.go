package main

import "fmt"

// A deferred or spawned method call whose receiver holds a call, beside a spread in its arguments: Go evaluates the
// receiver first, at the statement. A receiver passed by value was evaluated after the spread's results. And a map store
// keyed by string(b), whose key ran after a spread on the right.
type rbox struct{ n int }

type router struct{ rbox }

type rshower interface{ show(n int) }

func rnote(s string, n ...int) { lnote(fmt.Sprint(s, n)) }

func rmk(n int) rbox         { rnote("mk", n); return rbox{n} }
func rpmk(n int) *rbox       { rnote("pmk", n); return &rbox{n} }
func remk(n int) router      { rnote("outer", n); return router{rbox{n}} }
func rimk(n int) rshower     { rnote("iface", n); return rbox{n} }
func rpair(n int) (int, int) { rnote("pair", n); rlist[1].n++; return n, n + 1 }
func rcount(x ...int) int    { rnote("count", x...); return len(x) }
func rbytes(n int) []byte    { rnote("bytes", n); return []byte{byte('a' + n)} }

func (r rbox) show(n int)               { rnote("show", r.n, n) }
func (r rbox) two(a, b int)             { rnote("two", r.n, a, b) }
func (r rbox) many(x ...int)            { rnote("many", append([]int{r.n}, x...)...) }
func (r rbox) self(n int) rbox          { rnote("self", r.n, n); return rbox{n} }
func (r *rbox) pshow(n int)             { rnote("pshow", r.n, n) }
func (r rbox) send(c chan<- int, n int) { rnote("send", r.n, n); c <- n }

var rlist []rbox

func rdefer(label string, f func()) {
	rlist = []rbox{{1}, {2}, {3}}
	f()
	lflush(label)
}

func printDeferredReceivers() {
	rdefer("value", func() { defer rmk(1).show(rcount(rpair(wh(2)))) })
	rdefer("value, two", func() { defer rmk(1).two(wh(3), rcount(rpair(wh(2)))) })
	rdefer("literal", func() { defer rbox{wh(1)}.show(rcount(rpair(wh(2)))) })
	rdefer("chain", func() { defer rmk(1).self(wh(3)).show(rcount(rpair(wh(2)))) })
	rdefer("pointer read", func() { defer rpmk(1).show(rcount(rpair(wh(2)))) })
	rdefer("dereference", func() { defer (*rpmk(1)).show(rcount(rpair(wh(2)))) })
	rdefer("promoted", func() { defer remk(1).show(rcount(rpair(wh(2)))) })
	rdefer("field", func() { defer remk(1).rbox.show(rcount(rpair(wh(2)))) })
	rdefer("element", func() { defer rlist[wh(1)].show(rcount(rpair(wh(2)))) })
	rdefer("variadic", func() { defer rmk(1).many(rcount(rpair(wh(2))), wh(4), rcount(rpair(wh(5)))) })
	rdefer("spread in the receiver", func() { defer rmk(rcount(rpair(wh(1)))).show(rcount(rpair(wh(2)))) })
	rdefer("read beside", func() { defer rmk(1).show(rlist[1].n + rcount(rpair(wh(2)))) })
	rdefer("own spread", func() { defer rlist[wh(1)].two(rpair(rcount(rpair(wh(2))))) })
	rdefer("own spread, call", func() { defer rmk(1).two(rpair(wh(2))) })
	rdefer("pointer method", func() { defer rpmk(1).pshow(rcount(rpair(wh(2)))) })
	rdefer("interface", func() { defer rimk(1).show(rcount(rpair(wh(2)))) })
	rdefer("no call", func() { b := rbox{5}; defer b.show(rcount(rpair(wh(2)))); b.n = 6 })
	rdefer("loop", func() {
		for i := range 2 {
			defer rmk(i).show(rcount(rpair(wh(i + 5))))
		}
	})
	rdefer("go", func() {
		c := make(chan int)
		go rmk(1).send(c, rcount(rpair(wh(2))))
		<-c
	})
	rdefer("go literal", func() {
		c := make(chan int)
		go rbox{wh(1)}.send(c, wh(3)+rcount(rpair(wh(2))))
		<-c
	})
}

func printStoresByBytes() {
	m, x := map[string]int{}, 0
	m[string(rbytes(1))] = rcount(rpair(wh(2)))
	lflush("store")
	x, m[string(append([]byte("q"), rbytes(1)[:0]...))] = rpair(rcount(rpair(wh(2))))
	lflush("two values")
	m[string(rbytes(3))], x = wh(4), rcount(rpair(wh(2)))
	lflush("two stores")
	m[string(rbytes(4))] = m[string(rbytes(1))] + rcount(rpair(wh(2)))
	lflush("store and lookup")
	b := []byte("k")
	write := func() int { b[0] = 'z'; return 7 }
	m[string(b)] = write()
	fmt.Println(m, x)
}
