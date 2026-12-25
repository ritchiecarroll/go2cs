package main

import (
	"fmt"
	"sync"
	"time"
)

type (
	Cnt       int
	Nm        string
	Fl        float32
	Sm        uint8
	Rc        struct{ n int }
	Vl        struct{ s string }
	Gn[T any] struct{ v T }
	Fg        bool
	Iface     interface {
		one(n int)
		str(s string)
		two(n int, s string)
		nm(s Nm)
	}
)

const cI, cS, cF, cR = 5, "c", 1.5, 'r'

var wg sync.WaitGroup
var mu sync.Mutex

func out(vs ...any) {
	mu.Lock()
	for _, v := range vs {
		fmt.Printf("%T=%v ", v, v)
	}
	fmt.Println()
	mu.Unlock()
}
func (r *Rc) one(n int)              { out("one", r.n, n) }
func (r *Rc) str(s string)           { out("str", s) }
func (r *Rc) two(n int, s string)    { out("two", n, s) }
func (r *Rc) nm(s Nm)                { out("nm", s) }
func (r *Rc) cnt(c Cnt)              { out("cnt", c) }
func (r *Rc) f64(f float64)          { out("f64", f) }
func (r *Rc) f32(f Fl)               { out("f32", f) }
func (r *Rc) i32(n int32)            { out("i32", n) }
func (r *Rc) u8(n uint8)             { out("u8", n) }
func (r *Rc) sm(n Sm)                { out("sm", n) }
func (r *Rc) i64(n int64)            { out("i64", n) }
func (r *Rc) u(n uint)               { out("u", n) }
func (r *Rc) up(n uintptr)           { out("up", n) }
func (r *Rc) run(n rune)             { out("run", n) }
func (r *Rc) an(v any)               { out("an", v) }
func (r *Rc) va(n int, vs ...int)    { out("va", n, len(vs), vs) }
func (r *Rc) vs(vs ...string)        { out("vs", len(vs), vs) }
func (r *Rc) dur(d time.Duration)    { out("dur", d) }
func (r *Rc) cx(c complex128)        { out("cx", c) }
func (r *Rc) b(b bool)               { out("b", b) }
func (r *Rc) fg(b Fg)                { out("fg", b) }
func (r *Rc) ret(n int) (int, error) { out("ret", n); return n, nil }
func (v Vl) one(n int)               { out("Vl.one", v.s, n) }
func (v Vl) str(s string)            { out("Vl.str", v.s, s) }
func (g *Gn[T]) set(v T)             { out("set", v) }
func (g *Gn[T]) one(n int)           { out("gone", n) }
func fn(n int, s string)             { out("fn", n, s) }

func gen[T any](g *Gn[T], v T) { defer g.one(1 + 2); defer g.set(v) }

func main() {
	r, v, n := &Rc{1}, Vl{"v"}, 7
	var i Iface = r
	g, gs := &Gn[int]{}, &Gn[string]{}
	fv, fs := r.one, r.str
	func() {
		defer r.one(5 << 1)
		defer r.one(1 + 2)
		defer r.one((3))
		defer r.one(-(4))
		defer r.one(cI)
		defer r.one(cI + 1)
		defer r.one(cI << 2)
		defer r.one('a' + 1)
		defer r.one(7 / 2)
		defer r.one(len("abc") + 1)
		defer r.one(1 << 40)
		defer r.one(1<<40 + 1)
		defer r.one(^5)
		defer r.one(n + 1)
		defer r.one(6.0 / 2)
		defer r.str("a" + "b")
		defer r.str(cS + "x")
		defer r.str(("p"))
		defer r.str("a" + "b" + cS)
		defer r.str("one")
		defer r.str(`r` + "\n")
		defer r.two(1+2, "a"+"b")
		defer r.two(n, "a"+"b")
		defer r.two(5<<1, "z")
		defer r.nm("a" + "b")
		defer r.nm(cS + "q")
		defer r.cnt(1 + 2)
		defer r.f64(1 + 2)
		defer r.f64(cF * 2)
		defer r.f64(3 / 2.0)
		defer r.f64(cF)
		defer r.f64(-cF)
		defer r.f64(cI * 1.5)
		defer r.run(cR + 1)
		defer r.run(cR)
		defer r.i32(cI + 1)
		defer r.cx(cF * 2i)
		defer r.cx(cF + 1)
		defer r.f32(cF * 2)
		defer r.cnt(cI + 1)
		defer r.va(cI+1, cI*2)
		defer r.dur(cI * time.Second)
		defer r.an(cI + 1)
		defer r.an(cF * 2)
		defer r.sm(cI << 1)
		defer r.f32(1 << 3)
		defer r.i32(1 + 2)
		defer r.u8(1 + 2)
		defer r.sm(200 + 55)
		defer r.i64(1<<33 + 1)
		defer r.u(1 + 2)
		defer r.up(1 << 4)
		defer r.run('a' + 1)
		defer r.an(1 + 2)
		defer r.an("a" + "b")
		defer r.va(1+2, 3+4, 5<<1)
		defer r.va(1 + 2)
		defer r.vs("a"+"b", "c")
		defer r.dur(2*time.Second + 1)
		defer r.dur(1000 * 5)
		defer r.cx(1 + 2i)
		defer r.b(1 < 2)
		defer r.fg(1 < 2)
		defer r.ret(1 + 2)
	}()
	func() {
		defer i.one(5 << 1)
		defer i.str("a" + "b")
		defer i.two(1+2, "a"+"b")
		defer i.nm("a" + "b")
		defer v.one(1 + 2)
		defer v.str("a" + "b")
		defer g.set(1 + 2)
		defer g.one(1 + 2)
		defer gs.set("a" + "b")
		defer fv(1 + 2)
		defer fs("a" + "b")
		defer fn(1+2, "a"+"b")
		defer (*Rc).one(r, 1+2)
		defer Vl.str(v, "a"+"b")
		defer func(n int, s string) { out("lit", n, s) }(1+2, "a"+"b")
	}()
	gen(g, 1+2)
	gen(gs, "a"+"b")
	for _, f := range []func(){
		func() { go func() { defer wg.Done(); r.one(1 + 1) }() },
		func() { go doneInt(r.one, 1+2) },
		func() { go doneStr(i.str, "a"+"b") },
	} {
		wg.Add(1)
		f()
		wg.Wait()
	}
	c := make(chan string, 1)
	w := &wk{c}
	go w.put(5 << 1)
	fmt.Println(<-c)
	go w.puts("a" + "b")
	fmt.Println(<-c)
	go w.both(1+2, "a"+"b")
	fmt.Println(<-c)
}

type wk struct{ c chan string }

func (w *wk) put(n int)                { w.c <- fmt.Sprintf("%T %d", n, n) }
func (w *wk) puts(s string)            { w.c <- s }
func (w *wk) both(n int, s string)     { w.c <- fmt.Sprint(n, s) }
func doneInt(f func(int), n int)       { defer wg.Done(); f(n) }
func doneStr(f func(string), s string) { defer wg.Done(); f(s) }
