package main

import (
	"fmt"
	"reflect"

	"P3CB/lib"
)

type Q chan int
type Other chan int
type RO <-chan int
type SO chan<- int
type G[T any] chan T
type CC chan Q
type PS chan *int
type EI chan error
type PA chan [2]int

// Defined over named types that are not channels.
type QS []Q
type QS2 QS
type QM map[string]Q
type QM2 QM
type St struct {
	c Q
	m map[Q]int
}
type St2 St
type Mk func(int) Q
type Mk2 Mk
type L[T any] []T
type LI L[int]
type LL lib.List
type LT lib.Table
type LR lib.Rec
type LM lib.Maker
type Num int
type Num2 Num

func (q Q) put(v int) { q <- v }
func (q Q) get() int  { return <-q }
func (s QS2) total() int {
	t := 0
	for _, q := range s {
		t += len(q)
	}
	return t
}

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func sum[C ~chan int](c C) (t int) {
	for v := range c {
		t += v
	}
	return
}

func drain[C ~chan T, T any](c C) (out []T) {
	for {
		select {
		case v, ok := <-c:
			if !ok {
				return
			}
			out = append(out, v)
		default:
			return
		}
	}
}

func kind(x any) string {
	switch x.(type) {
	case Q:
		return "Q"
	case Other:
		return "Other"
	case RO:
		return "RO"
	case SO:
		return "SO"
	case chan int:
		return "chan int"
	case G[int]:
		return "G[int]"
	case lib.Raw:
		return "lib.Raw"
	}
	return "?"
}

func main() {
	q := make(Q, 3)
	q.put(1)
	q <- 2
	line(1, len(q), cap(q), q.get(), <-q, len(q))
	c := (chan int)(q)
	c <- 5
	q2 := Q(c)
	line(2, <-q2, q2 == q, q == nil, Q(nil) == nil)
	var ro RO = c
	var so SO = c
	so <- 6
	line(3, <-ro, kind(q), kind(c), kind(ro), kind(so))
	g := make(G[int], 2)
	g <- 3
	g <- 4
	close(g)
	line(4, sum(g), kind(g))
	gs := make(G[string], 2)
	gs <- "a"
	gs <- "b"
	line(5, drain(gs), len(gs))
	cc := make(CC, 1)
	cc <- q
	got := <-cc
	got <- 9
	line(6, <-q, got == q)
	x := 4
	ps := make(PS, 1)
	ps <- &x
	*(<-ps)++
	line(7, x)
	ei := make(EI, 2)
	ei <- nil
	ei <- fmt.Errorf("e")
	e1, e2 := <-ei, <-ei
	line(8, e1 == nil, e2)
	pa := make(PA, 1)
	pa <- [2]int{1, 2}
	close(pa)
	a, ok := <-pa
	z, ok2 := <-pa
	line(9, a, ok, z, ok2, len(z))
	qs := QS2{make(Q, 1), make(Q, 2)}
	qs[0] <- 1
	qs[1] <- 1
	qs[1] <- 1
	line(10, qs.total(), len(QS(qs)), len([]Q(qs)))
	qm := QM2{"a": q}
	qm["a"] <- 7
	line(11, <-QM(qm)["a"], len(qm))
	st := St2{c: q, m: map[Q]int{q: 1}}
	st.c <- 8
	line(12, <-St(st).c, st.m[q], len(st.m))
	var mk Mk2 = func(n int) Q { return make(Q, n) }
	line(13, cap(mk(4)), cap(Mk(mk)(5)))
	li := LI{1, 2}
	line(14, len(li), L[int](li)[1])
	ll := LL{1, 2, 3}
	lt := LT{"k": 2}
	line(15, len(ll), lib.List(ll)[2], lt["k"], len(lib.Table(lt)))
	lr := LR{C: lib.NewRaw(2)}
	lib.Push(lr.C, 4)
	line(16, lr.C.Size(), lr.C.Pop(), lib.Rec(lr).C == lr.C)
	var lm LM = func(n int) lib.Raw { return lib.NewRaw(n) }
	line(17, cap(lm(3)), cap(lib.Maker(lm)(2)))
	n := make(lib.Names, 2)
	lib.Fill(n, "x", "y")
	line(18, <-n, <-n, kind(lib.NewRaw(0)))
	var sink lib.Sink = (chan string)(n)
	sink <- "z"
	line(19, <-n)
	var num Num2 = 3
	line(20, Num(num)+1, int(num))
	line(21, reflect.TypeOf(q).Kind(), reflect.TypeOf(ro).ChanDir(), reflect.TypeOf(so).ChanDir(), reflect.TypeOf(g).Elem(), reflect.ValueOf(q).Cap())
	fmt.Printf("22 %T %T %T %T %T %T %T\n", q, ro, g, qs, st, lr, lm)
	var o Other
	line(23, o == nil, len(o), cap(o), kind(o))
	done := make(chan struct{})
	work := make(Q)
	go func() {
		defer close(done)
		for v := range work {
			x += v
		}
	}()
	work <- 10
	work <- 20
	close(work)
	<-done
	line(24, x)
	select {
	case v := <-q:
		line(25, "got", v)
	case o <- 1:
		line(25, "sent")
	default:
		line(25, "none")
	}
}
