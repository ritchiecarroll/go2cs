package main

import "fmt"

type My int
type T struct{ N int }

func (t T) M(v ...byte)               { fmt.Println("M", t.N, v) }
func (t *T) P(v ...float32)           { fmt.Println("P", t.N, v) }
func (t T) One(b byte)                { fmt.Println("One", t.N, b) }
func (t T) Q(s string, v ...My)       { fmt.Println("Q", t.N, s, v) }
func (t T) A(v ...any)                { fmt.Printf("A %d %v %T\n", t.N, v, v[0]) }
func (t T) R(v ...rune)               { fmt.Println("R", t.N, v) }
func (t T) C(v ...complex64)          { fmt.Println("C", t.N, v) }
func (t T) I(v ...int)                { fmt.Println("I", t.N, v) }
func (t T) U(a uint16, v ...uint64)   { fmt.Println("U", t.N, a, v) }
func (t T) F(f float64, v ...float64) { fmt.Println("F", t.N, f, v) }
func f(v ...byte)                     { fmt.Println("f", v) }

const k = 9

type E struct{ *T }

func main() {
	t := T{1}
	p := &t
	e := E{p}
	n := 5
	func() { defer t.M(7, 8); t.N++ }()
	func() { defer p.P(1.5, 2) }()
	func() { defer t.One(9) }()
	func() { defer f(1, 2) }()
	func() { defer t.Q("q", 1, k, My(n)) }()
	func() { defer t.A(1, 'c', 2.5, k) }()
	func() { defer t.R('a', 98, k) }()
	func() { defer t.C(1, 2i) }()
	func() { defer t.I(1, k, n) }()
	func() { defer t.U(1, 1<<40, k, uint64(n)) }()
	func() { defer t.F(1, 2, 0.5, k) }()
	func() { defer e.M(1, 'x', k) }()
	func() { defer e.P(1, k) }()
	func() { defer (*p).M(3, 4) }()
	func() { defer T{8}.M(5) }()
	func() { defer t.M() }()
	func() { defer t.M('a'+1, 1<<3, 2*3, (7), k+1, -(-5), 0x7f&0x3f) }()
	func() { defer t.One('a' + 1) }()
	func() { defer t.One(1 << 3) }()
	func() { defer p.One(k*2 + 1) }()
	func() { defer t.F(1<<3, 1+0.5, 'a'/2.0, k/2) }()
	func() { defer t.U(1<<3, 1<<40+1, 'z'-'a') }()
	func() { defer t.R('a'+1, 'b'-'a'+k) }()
	func() { defer t.C(1+2i, 3*(1i), 'a') }()
	func() { defer t.Q("q", 1+2, k<<1, My(3)+1) }()
	func() { defer t.A('a'+1, 1<<3, 1.5*2, k+0.5, 2i*2i) }()
	func() { defer t.I('a'+1, 1<<3, k-1, len("abc")) }()
	var i interface{ M(v ...byte) } = t
	func() { defer i.M('a'+1, 1<<3) }()
	g := G[byte]{1}
	func() { defer g.M(7, 'a'+1) }()
	func() { defer (&g).P(1<<3, 'a'+1, 0x7f) }()
	func() { defer G[float32]{2}.M(1, 1.5*3) }()
	done := make(chan bool)
	run := func(f func()) { go func() { f(); done <- true }(); <-done }
	run(func() { t.M(3) })
	c := make(chan int, 4)
	go W{c, 1}.Send('a'+1, 1<<3)
	fmt.Println(<-c)
	go G[uint16]{3}.S(c, 'a'+1, 1<<3, 0x7f)
	fmt.Println(<-c)
	go func(v ...byte) { c <- len(v) }(1, 2, 3)
	fmt.Println(<-c)
	go W{c, 7}.Send(1, 2)
	fmt.Println(<-c)
	go (&W{c, 8}).Put(1, k, 'z')
	fmt.Println(<-c)
}

type W struct {
	c chan int
	n int
}

func (w W) Send(v ...byte)  { w.c <- len(v) + int(v[0]) + w.n }
func (w *W) Put(v ...int64) { w.c <- len(v) + int(v[2]) + w.n }

type G[T ~uint8 | ~uint16 | ~float32] struct{ n T }

func (g G[T]) M(v ...T)             { fmt.Println("G.M", g.n, v) }
func (g *G[T]) P(a T, v ...T)       { fmt.Println("G.P", g.n, a, v) }
func (g G[T]) S(c chan int, v ...T) { c <- len(v) + int(v[1]) + int(g.n) }
