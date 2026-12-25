package main

import (
	"fmt"
	"reflect"
	"sync"

	"P3CA/lib"
)

type Q chan int
type R Q
type S R
type Other chan int
type Other2 Other
type RO <-chan int
type RO2 RO
type SO chan<- int
type SO2 SO
type G[T any] chan T
type GI G[int]
type GS[T any] G[T]
type GSI GS[int]
type CC chan Q
type CC2 CC
type CR chan R
type PS chan *int
type PS2 PS
type EI chan error
type EI2 EI
type PA chan [2]int
type PA2 PA
type AliasQ = Q
type OverAlias AliasQ
type LN lib.Names
type LN2 LN
type LE lib.Events
type LB lib.IntBox
type LS lib.Sink2
type St struct {
	c S
	m map[R]int
}
type Emb struct{ R }

func (r R) put(v int) { r <- v }
func (r R) get() int  { return <-r }
func (s S) get() int  { return <-s * 10 }
func (s *S) reset()   { *s = nil }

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

func recvAll[C ~<-chan T, T any](c C) (n int) {
	for range c {
		n++
	}
	return
}

func kind(x any) string {
	switch x.(type) {
	case Q:
		return "Q"
	case R:
		return "R"
	case S:
		return "S"
	case Other:
		return "Other"
	case Other2:
		return "Other2"
	case RO2:
		return "RO2"
	case SO2:
		return "SO2"
	case GI:
		return "GI"
	case GSI:
		return "GSI"
	case OverAlias:
		return "OverAlias"
	case LE:
		return "LE"
	case lib.Events:
		return "lib.Events"
	case chan int:
		return "chan int"
	}
	return "?"
}

func pass(s S) S       { return s }
func first(ss ...S) S  { return ss[0] }
func plain(c chan int) { c <- 77 }

func main() {
	s := make(S, 3)
	s <- 1
	r := R(s)
	r.put(2)
	q := Q(r)
	q <- 3
	line(1, len(s), cap(s), s.get(), r.get(), <-q, len(q))
	line(2, S(q) == s, R(Q(s)) == r, kind(s), kind(r), kind(q), kind((chan int)(s)))
	o := Other(q)
	o2 := Other2(o)
	o2 <- 4
	line(3, <-s, kind(o), kind(o2), S(R(Q(Other(o2)))) == s)
	plain((chan int)(s))
	plain(q)
	line(4, <-r, <-s, pass(s) == s, first(s, nil) == s)
	c := make(chan int, 2)
	var ro RO2 = c
	var so SO2 = c
	so <- 5
	so <- 6
	line(5, <-ro, <-RO(ro), kind(ro), kind(so), len(ro), cap(so))
	gi := make(GI, 2)
	gi <- 3
	gi <- 4
	close(gi)
	line(6, sum(gi), kind(gi))
	gsi := make(GSI, 2)
	gsi <- 7
	line(7, drain(gsi), kind(gsi), drain(GS[int](gsi)), len(G[int](GS[int](gsi))))
	cc := make(CC2, 1)
	cc <- q
	got := <-cc
	got <- 9
	cr := make(CR, 1)
	cr <- r
	line(8, <-s, got == q, <-cr == r)
	x := 4
	ps := make(PS2, 1)
	ps <- &x
	*(<-ps)++
	ei := make(EI2, 2)
	ei <- nil
	ei <- fmt.Errorf("e")
	e1, e2 := <-ei, <-ei
	line(9, x, e1 == nil, e2)
	pa := make(PA2, 1)
	pa <- [2]int{1, 2}
	close(pa)
	a, ok := <-pa
	z, ok2 := <-pa
	line(10, a, ok, z, ok2, len(z))
	oa := make(OverAlias, 1)
	oa <- 1
	line(11, <-Q(oa), kind(oa), AliasQ(oa) == Q(oa))
	ln := make(LN2, 2)
	ln <- "x"
	lib.Names(ln) <- "y"
	line(12, <-LN(ln), <-ln)
	le := LE(lib.NewEvents(2))
	lib.Push(lib.Events(le), 4)
	le <- 5
	line(13, lib.Events(le).Size(), lib.Events(le).Pop(), lib.Raw(lib.Events(le)).Pop(), kind(le), kind(lib.Events(le)))
	lb := make(LB, 1)
	lb <- 6
	line(14, <-lib.IntBox(lb), sum(func() LB { lb <- 2; close(lb); return lb }()))
	names := make(chan string, 1)
	var ls LS = names
	ls <- "s"
	line(15, <-names)
	st := St{c: s, m: map[R]int{r: 1, make(R): 2}}
	st.c <- 8
	st.m[r]++
	line(16, <-st.c, st.m[r], st.m[R(s)], len(st.m))
	e := Emb{r}
	e.put(11)
	e.R <- 12
	line(17, e.get(), <-e.R, e.R == r)
	p := &s
	*p <- 13
	line(18, <-*p, *p == s)
	t := s
	t.reset()
	line(19, t == nil, s == nil, len(t), cap(t))
	var i any = r
	_, isR := i.(R)
	_, isQ := i.(Q)
	_, isC := i.(chan int)
	line(20, isR, isQ, isC, i == any(r), i == any(q), any(S(nil)) == nil)
	line(21, reflect.TypeOf(s).Kind(), reflect.TypeOf(ro).ChanDir(), reflect.TypeOf(so).ChanDir(), reflect.TypeOf(gi).Elem(), reflect.ValueOf(s).Cap(), reflect.TypeOf(s).ConvertibleTo(reflect.TypeOf(q)))
	fmt.Printf("22 %T %T %T %T %T %T %T %T\n", s, r, ro, gi, gsi, cc, st, e)
	var wg sync.WaitGroup
	work := make(S)
	total := 0
	wg.Add(1)
	go func() {
		defer wg.Done()
		for v := range R(work) {
			total += v
		}
	}()
	for k := 1; k <= 4; k++ {
		work <- k
	}
	close(work)
	wg.Wait()
	line(23, total, recvAll(RO2((chan int)(func() S { d := make(S, 2); d <- 1; d <- 1; close(d); return d }()))))
	var none S
	select {
	case v := <-s:
		line(24, "got", v)
	case none <- 1:
		line(24, "sent")
	case R(none) <- 2:
		line(24, "sent2")
	default:
		line(24, "none")
	}
	s <- 21
	select {
	case v, ok := <-R(s):
		line(25, v, ok)
	case <-none:
		line(25, "nil")
	}
	rv := reflect.ValueOf(s)
	rv.Send(reflect.ValueOf(31))
	v, ok3 := rv.Recv()
	line(26, v.Int(), ok3, rv.Type() == reflect.TypeOf(S(nil)))
}
