package lib

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const D = 700 * time.Millisecond

type Waiter interface{ Wait() int }
type Wide interface {
	Waiter
	Other() int
}
type ptr struct{ n int }

func (p *ptr) Wait() int  { w(); return p.n }
func (p *ptr) Other() int { return 2 }

type val struct{ n int }

func (p val) Wait() int { w(); return p.n }

type mark struct{ n int }

func (p *mark) Wait() int { where(1); w(); return p.n }

type markVal struct{ n int }

func (p markVal) Wait() int { where(1); w(); return p.n }

type starts struct{ n int }

func (p *starts) Wait() int { c := make(chan int); go send(c); return p.n * <-c }

type fn func() int

func (f fn) Wait() int { return f() }

type outer struct{ ptr }
type outerPtr struct{ *ptr }
type box[T any] struct{ v T }

func (b *box[T]) Wait() int { w(); return 1 }

type hold struct{ f func() int }

func where(skip int) string         { pc, _, _, _ := runtime.Caller(skip); return runtime.FuncForPC(pc).Name() }
func w()                            { time.Sleep(D) }
func w2()                           { time.Sleep(D / 2) }
func one() int                      { time.Sleep(D / 2); return 1 }
func sleep1() int                   { w(); return 1 }
func send(c chan int)               { w(); c <- 1 }
func recv(c chan int)               { w(); <-c }
func sendClose(c chan int)          { w(); c <- 1; c <- 2; close(c) }
func unlock(m *sync.Mutex)          { w(); m.Unlock() }
func unlockRW(m *sync.RWMutex)      { w(); m.Unlock() }
func signal(c *sync.Cond, ok *bool) { w(); c.L.Lock(); *ok = true; c.L.Unlock(); c.Broadcast() }
func done(g *sync.WaitGroup)        { w(); g.Done() }
func apply(f func() int) int        { return f() }
func maker() func() int             { return func() int { w(); return 1 } }
func viaIface(x Waiter) int         { return x.Wait() }
func gen[T any](v T) T              { w(); return v }
func genW[T Waiter](v T) int        { return v.Wait() }
func rec() (r int) {
	defer func() {
		if e := recover(); e != nil {
			r = 1
		}
	}()
	w()
	panic("x")
}
func namedRes() (r int) { w(); r = 1; return }
func two() (int, int)   { w(); return 1, 2 }
func add(a, b int) int  { return a + b }
func vari(x ...int) int { w(); return len(x) }
func recur(n int) int {
	if n == 0 {
		w()
		return 1
	}
	return recur(n-1) + 1
}
func writePipe(p *io.PipeWriter) { w(); p.Write([]byte("hi!")); p.Close() }
func writeConn(c net.Conn)       { w(); c.Write([]byte("hi!")); c.Close() }
func readAll(r io.Reader)        { io.ReadAll(r) }
func store(p *int)               { w(); *p = 1 }
func lenw(s string) int          { w(); return len(s) }

func Sleep() int    { w(); return 1 }
func ChanRecv() int { c := make(chan int); go send(c); return <-c }
func ChanRecvOK() int {
	c := make(chan int)
	go send(c)
	v, ok := <-c
	if !ok {
		return 0
	}
	return v
}
func ChanSend() int { c := make(chan int); go recv(c); c <- 1; return 1 }
func ChanRange() int {
	c := make(chan int)
	go sendClose(c)
	s := 0
	for v := range c {
		s += v
	}
	return s
}
func Sel() int {
	c, e := make(chan int), make(chan int)
	go send(c)
	select {
	case v := <-c:
		return v
	case <-e:
		return 9
	}
}
func SelTimeout() int {
	c := make(chan int)
	select {
	case v := <-c:
		return v
	case <-time.After(D):
		return 1
	}
}
func SelSend() int {
	c := make(chan int)
	go recv(c)
	select {
	case c <- 1:
		return 1
	case <-time.After(20 * D):
		return 9
	}
}
func Mutex() int {
	var m sync.Mutex
	m.Lock()
	go unlock(&m)
	m.Lock()
	m.Unlock()
	return 1
}
func Rwmutex() int {
	var m sync.RWMutex
	m.Lock()
	go unlockRW(&m)
	m.RLock()
	m.RUnlock()
	return 1
}
func Cond() int {
	m := &sync.Mutex{}
	c := sync.NewCond(m)
	ok := false
	go signal(c, &ok)
	m.Lock()
	for !ok {
		c.Wait()
	}
	m.Unlock()
	return 1
}
func Waitgroup() int { var g sync.WaitGroup; g.Add(1); go done(&g); g.Wait(); return 1 }
func WgGo() int {
	var g sync.WaitGroup
	g.Add(2)
	go done(&g)
	go done(&g)
	g.Wait()
	return 2
}
func Once() int { var o sync.Once; o.Do(w); return 1 }
func Ctx() int {
	x, stop := context.WithTimeout(context.Background(), D)
	defer stop()
	<-x.Done()
	return 1
}
func Timer() int            { t := time.NewTimer(D); <-t.C; return 1 }
func Ticker() int           { t := time.NewTicker(D); defer t.Stop(); <-t.C; return 1 }
func Closure() int          { g := func() int { w(); return 1 }; return g() }
func ClosureNow() int       { return func() int { w(); return 1 }() }
func ClosureCapture() int   { s := 0; g := func(k int) { w(); s += k }; g(1); return s }
func FuncParam() int        { return apply(func() int { w(); return 1 }) }
func FuncField() int        { h := hold{func() int { w(); return 1 }}; return h.f() }
func FuncMap() int          { m := map[string]func() int{"a": sleep1}; return m["a"]() }
func FuncNamed() int        { g := sleep1; return g() }
func FuncReturned() int     { return maker()() }
func MethodValue() int      { g := (&ptr{1}).Wait; return g() }
func MethodExpr() int       { return (*ptr).Wait(&ptr{1}) }
func PtrMethod() int        { return (&ptr{1}).Wait() }
func ValMethod() int        { return val{1}.Wait() }
func Iface() int            { var x Waiter = &ptr{1}; return x.Wait() }
func IfaceVal() int         { var x Waiter = val{1}; return x.Wait() }
func IfacePtrVal() int      { var x Waiter = &val{1}; return x.Wait() }
func IfaceEmbed() int       { x := struct{ Waiter }{&ptr{1}}; return x.Wait() }
func IfaceWide() int        { var x Wide = &ptr{1}; var y Waiter = x; return y.Wait() }
func IfaceMarked() int      { var x Waiter = &mark{1}; return x.Wait() }
func IfaceMarkedVal() int   { var x Waiter = markVal{1}; return x.Wait() }
func IfaceGo() int          { var x Waiter = &starts{1}; return x.Wait() }
func IfaceFunc() int        { var x Waiter = fn(sleep1); return x.Wait() }
func Promoted() int         { x := &outer{ptr{1}}; return x.Wait() }
func PromotedPtr() int      { return outerPtr{&ptr{1}}.Wait() }
func IfacePromoted() int    { var x Waiter = &outer{ptr{1}}; return x.Wait() }
func IfacePromotedPtr() int { var x Waiter = outerPtr{&ptr{1}}; return x.Wait() }
func IfaceArg() int         { return viaIface(&ptr{1}) }
func TypeSwitch() int {
	var x any = &ptr{1}
	switch y := x.(type) {
	case Waiter:
		return y.Wait()
	}
	return 0
}
func Assert() int {
	var x any = &ptr{1}
	if y, ok := x.(Waiter); ok {
		return y.Wait()
	}
	return 0
}
func Generic() int        { return gen(1) }
func GenericIface() int   { return genW(&ptr{1}) }
func GenericMethod() int  { return (&box[int]{1}).Wait() }
func GenericIfaceOf() int { var x Waiter = &box[int]{1}; return x.Wait() }
func DeferWait() int      { defer w(); return 1 }
func DeferClosure() int   { s := 0; func() { defer func() { w(); s++ }(); s++ }(); return s }
func Recovered() int      { return rec() }
func Named() int          { return namedRes() }
func Tuple() int          { a, b := two(); return a + b }
func ArgOrder() int       { return add(one(), one()) }
func Cond2() int {
	if one() == 1 && one() == 1 {
		return 1
	}
	return 0
}
func ForCond() int {
	n := 0
	for one() == 1 {
		n++
		if n == 2 {
			break
		}
	}
	return n
}
func SwitchInit() int {
	switch x := one(); x {
	case 1:
		return 1
	}
	return 0
}
func Label() int {
	n := 0
out:
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			w2()
			n++
			if n == 2 {
				break out
			}
		}
	}
	return n
}
func RangeInt() int {
	n := 0
	for range 2 {
		w2()
		n++
	}
	return n
}
func RangeSlice() int {
	n := 0
	for _, x := range []int{1, 2} {
		w2()
		n += x
	}
	return n
}
func RangeMap() int {
	n := 0
	for _, x := range map[int]int{1: 1, 2: 2} {
		w2()
		n += x
	}
	return n
}
func RangeFuncBody() int {
	n := 0
	for x := range slices.Values([]int{1, 2}) {
		w2()
		n += x
	}
	return n
}
func Variadic() int  { return vari(1, 2) }
func Recursive() int { return recur(3) }
func Pipe() int      { r, p := io.Pipe(); go writePipe(p); b, _ := io.ReadAll(r); return len(b) }
func Bufio() int {
	r, p := io.Pipe()
	go writePipe(p)
	s, _ := bufio.NewReader(r).ReadString('!')
	return len(s)
}
func Scanner() int {
	r, p := io.Pipe()
	go writePipe(p)
	s := bufio.NewScanner(r)
	n := 0
	for s.Scan() {
		n += len(s.Text())
	}
	return n
}
func Copy() int    { r, p := io.Pipe(); go writePipe(p); n, _ := io.Copy(io.Discard, r); return int(n) }
func NetPipe() int { a, b := net.Pipe(); go writeConn(a); d, _ := io.ReadAll(b); return len(d) }
func Fprintf() int {
	r, p := io.Pipe()
	go readAll(r)
	w()
	n, _ := fmt.Fprintf(p, "%d!", 42)
	p.Close()
	return n
}
func Array() int     { a := [2]int{one(), 2}; return a[0] + a[1] }
func StructLit() int { p := ptr{one()}; return p.n }
func MapLit() int    { m := map[int]int{1: one()}; return m[1] }
func Compound() int  { s := 1; s += one(); return s }
func Index() int     { a := []int{5, 6}; return a[one()] }
func PtrParam() int  { n := 0; store(&n); return n }
func SortLess() int {
	a := []int{2, 1}
	sort.Slice(a, func(i, j int) bool { w2(); return a[i] < a[j] })
	return a[0]
}
func MapFunc() int   { return len(strings.Map(func(r rune) rune { w(); return r }, "a")) }
func AfterFunc() int { c := make(chan int, 1); time.AfterFunc(D, func() { c <- 1 }); return <-c }
func GoClosure() int { c := make(chan int); go func() { w(); c <- 1 }(); return <-c }
func BytesView() int { b := []byte("ab"); return lenw(string(b)) }
