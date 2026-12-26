// Maps and channels in and out of a type parameter over them, and a select on one.
package main

import (
	"fmt"
	"sort"
)

type Dict map[string]int
type Other map[string]int
type Pipe chan int
type Recv <-chan int
type Send chan<- int

func conv[M ~map[K]V, K comparable, V any](in map[K]V) M { return M(in) }
func ret[M ~map[K]V, K comparable, V any](in map[K]V) M  { return in }
func decl[M ~map[K]V, K comparable, V any](in map[K]V) M {
	var m M = in
	var n M
	n = in
	_ = n
	return m
}
func back[M ~map[K]V, K comparable, V any](m M) map[K]V    { return (map[K]V)(m) }
func backRet[M ~map[K]V, K comparable, V any](m M) map[K]V { return m }
func backVar[M ~map[K]V, K comparable, V any](m M) map[K]V {
	var p map[K]V = m
	q := map[K]V(m)
	q = m
	_ = q
	return p
}
func same[M ~map[string]int](m M) M                   { return M(m) }
func named[M ~map[string]int](m M) Dict               { return Dict(m) }
func fromNamed[M ~map[string]int](d Dict) M           { return M(d) }
func across[A, B ~map[string]int](a A) B              { return B(a) }
func isNil[M ~map[string]int](in map[string]int) bool { return M(in) == nil }
func pass[M ~map[string]int](m M) int                 { return size(m) + size(map[string]int(m)) }
func size(m map[string]int) int                       { return len(m) }
func take[M ~map[string]int](m M, k string)           { m[k] = 100 }
func give[M ~map[string]int](in map[string]int)       { take[M](in, "given"); take(M(in), "conv") }
func many[M ~map[string]int](in map[string]int) (M, []M, map[string]M) {
	return in, []M{in, M(in)}, map[string]M{"x": in}
}
func field[M ~map[string]int](in map[string]int) M {
	s := struct{ m M }{in}
	s.m = in
	return s.m
}
func nilled[M ~map[string]int]() (M, bool) { m := M(nil); return m, m == nil }
func litMaps[M ~map[string]int](m M) ([]map[string]int, struct{ m map[string]int }) {
	c := make(chan map[string]int, 1)
	c <- m
	return []map[string]int{m, <-c}, struct{ m map[string]int }{m}
}
func nilledC[C ~chan int]() bool { return C(nil) == nil }
func lits[C ~chan int](c C) ([]chan int, []<-chan int, map[string]chan int) {
	return []chan int{c}, []<-chan int{c}, map[string]chan int{"c": c}
}
func ifaces[M ~map[string]int](in map[string]int) any { return M(in) }

type box[M ~map[K]V, K comparable, V any] struct{ m M }

func (b *box[M, K, V]) set(in map[K]V)                                { b.m = in }
func (b box[M, K, V]) plain() map[K]V                                 { return b.m }
func newBox[M ~map[K]V, K comparable, V any](in map[K]V) box[M, K, V] { return box[M, K, V]{m: in} }

func plainC[C ~chan E, E any](c C) chan E     { return (chan E)(c) }
func plainRet[C ~chan E, E any](c C) chan E   { return c }
func recvOnly[C ~chan E, E any](c C) <-chan E { return (<-chan E)(c) }
func recvRet[C ~chan E, E any](c C) <-chan E  { return c }
func sendOnly[C ~chan E, E any](c C) chan<- E { return (chan<- E)(c) }
func toC[C ~chan E, E any](c chan E) C        { return C(c) }
func toCRet[C ~chan E, E any](c chan E) C     { return c }
func dir[C ~chan int](c C) any                { return (<-chan int)(c) }
func namedC[C ~chan int](c C) Pipe            { return Pipe(c) }
func passC[C ~chan int](c C, v int)           { put(c, v); put(chan int(c), v) }
func put(c chan<- int, v int)                 { c <- v }
func recvParam[C ~<-chan int](c C) <-chan int { return (<-chan int)(c) }

func try[C ~chan E, E any](c C) (E, bool) {
	select {
	case v, ok := <-c:
		return v, ok
	default:
		var z E
		return z, false
	}
}
func tryRecv[C ~<-chan E, E any](c C) (v E, got bool) {
	select {
	case v = <-c:
		return v, true
	default:
	}
	return
}
func trySend[C ~chan<- E, E any](c C, v E) bool {
	select {
	case c <- v:
		return true
	default:
		return false
	}
}
func both[C ~chan int, D ~chan string](c C, d D, stop <-chan bool) string {
	r := ""
	for n := 0; n < 4; n++ {
		select {
		case v := <-c:
			r += fmt.Sprint(v, " ")
		case s, ok := <-d:
			r += fmt.Sprint(s, ok, " ")
		case <-stop:
			return r + "stop"
		}
	}
	return r
}
func relay[C ~chan int](in, out C) {
	for v := range in {
		select {
		case out <- v * 2:
		}
	}
	close(out)
}
func nilCase[C ~chan int](c C) string {
	select {
	case <-c:
		return "got"
	default:
		return "default"
	}
}

func keys(m map[string]int) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func main() {
	in := map[string]int{"a": 1}
	d := conv[Dict](in)
	d["b"] = 2
	fmt.Println(in, len(ret[Dict](in)), len(decl[map[string]int](in)), len(decl[Dict](in)))
	p := back(d)
	p["c"] = 3
	fmt.Println(len(in), len(backRet(d)), len(backVar(d)), len(back(in)))
	fmt.Printf("%T %T %T %T %T\n", d, p, same(d), named(d), fromNamed[Other](d))
	fmt.Printf("%T %v %v %v\n", across[Dict, Other](d), isNil[Dict](nil), isNil[Dict](in), isNil[map[string]int](nil))
	give[Dict](in)
	give[map[string]int](in)
	fmt.Println(pass(d), keys(in))
	x, y, z := many[Dict](in)
	x["d"] = 4
	fmt.Println(len(y[0]), len(y[1]), len(z["x"]), len(field[Other](in)))
	_, isDict := ifaces[Dict](in).(Dict)
	_, isPlain := ifaces[map[string]int](in).(map[string]int)
	fmt.Println(isDict, isPlain)
	b := newBox[Dict](in)
	b.set(map[string]int{"z": 26})
	fmt.Println(b.plain(), b.m)

	ms, st := litMaps(Dict{"l": 1})
	ms[0]["m"] = 2
	fmt.Println(len(ms[1]), len(st.m))
	nd, isNilD := nilled[Dict]()
	fmt.Println(nd == nil, isNilD, nilledC[Pipe]())
	c := make(chan int, 4)
	k := make(Pipe, 4)
	plainC(k) <- 1
	plainRet(k) <- 2
	sendOnly(k) <- 3
	fmt.Println(<-recvOnly(k), <-recvRet(k), len(k), cap(plainC(k)))
	toC[Pipe](c) <- 4
	toCRet[Pipe](c) <- 5
	fmt.Println(<-c, <-c)
	fmt.Printf("%T %T %T %T %T %T\n", dir(c), dir(k), toC[Pipe](c), plainC(k), namedC(c), recvOnly(k))
	passC(k, 7)
	fmt.Println(<-k, <-k, <-k)
	c <- 8
	fmt.Println(<-recvParam[Recv](c))
	fmt.Println(try(k))
	k <- 9
	fmt.Println(try(k))
	c <- 10
	fmt.Println(tryRecv(Recv(c)))
	fmt.Println(tryRecv((<-chan int)(c)))
	one := make(chan int, 1)
	fmt.Println(trySend(Send(one), 11), trySend(Send(one), 12), trySend((chan<- int)(one), 13), <-one)
	close(k)
	fmt.Println(try(k))
	s, stop := make(chan string, 2), make(chan bool, 1)
	s <- "s"
	r := both(make(Pipe), s, func() <-chan bool { go func() { stop <- true }(); return stop }())
	fmt.Println(r == "strue stop" || r == "stop")
	i, o := make(Pipe), make(Pipe)
	go relay(i, o)
	go func() { i <- 1; i <- 2; close(i) }()
	for v := range o {
		fmt.Print(v, " ")
	}
	fmt.Println(nilCase[Pipe](nil), nilCase[chan int](nil))
	l1, l2, l3 := lits(make(Pipe, 5))
	l1[0] <- 1
	fmt.Printf("%d %d %d %T %T\n", len(l1[0]), len(l2[0]), len(l3["c"]), l1[0], l2[0])
	fmt.Println(plainC(k) == plainRet(k), (chan int)(k) == plainC(k), plainC[Pipe](nil) == nil)
}
