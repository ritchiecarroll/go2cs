package main

import "fmt"

type inner struct{ v int }

func (i *inner) Set(v int) { i.v = v }

type outer struct {
	inner
	w int
}

type holder[A ~[2]outer] struct {
	n   int
	arr A
}

type embeds[A ~[2]outer] struct {
	holder[A]
	z int
}

type ptrEmbeds[A ~[2]outer] struct{ *holder[A] }

func leaf[A ~[2]outer](h holder[A], v int) string {
	q := &h.arr[1].v
	*q = v
	return fmt.Sprint(h)
}

func recv[A ~[2]outer](h holder[A], v int) string {
	h.arr[1].Set(v)
	h.arr[0].inner.Set(v + 1)
	return fmt.Sprint(h)
}

func recvPtr[A ~[2]outer](h *holder[A], v int) {
	h.arr[1].Set(v)
	(*h).arr[0].Set(v + 1)
}

func methodValue[A ~[2]outer](h holder[A], v int) string {
	f := h.arr[1].Set
	f(v)
	return fmt.Sprint(h)
}

func deferred[A ~[2]outer](h *holder[A], v int) {
	defer h.arr[1].Set(v)
}

func sliceRecv[A ~[2]outer](ss []A, v int) string {
	ss[1][0].Set(v)
	q := &ss[0][1].w
	*q = v
	return fmt.Sprint(ss)
}

func promoted[A ~[2]outer](e embeds[A], v int) string {
	q := &e.arr[1].w
	*q = v
	e.arr[0].Set(v)
	return fmt.Sprint(e)
}

func promotedPtr[A ~[2]outer](e ptrEmbeds[A], v int) string {
	q := &e.arr[1].w
	*q = v
	return fmt.Sprint(*e.holder)
}

func arrayOf[A ~[2]outer](hs [2]holder[A], v int) string {
	q := &hs[1].arr[0].w
	*q = v
	return fmt.Sprint(hs)
}

func callResult[A ~[2]outer](h *holder[A], v int) {
	get := func() *holder[A] { return h }
	q := &get().arr[1].w
	*q = v
}

func sliceCall[A ~[2]outer](ss []A, v int) {
	get := func() []A { return ss }
	q := &get()[1][0].w
	*q = v
}

func mapPtr[A ~[2]outer](m map[string]*holder[A], v int) {
	q := &m["a"].arr[1].w
	*q = v
}

func (h *holder[A]) set(i, v int) {
	q := &h.arr[i].w
	*q = v
}

func (h *holder[A]) incr(i int) { h.arr[i].w++ }

func main() {
	type A = [2]outer
	mk := func() holder[A] { return holder[A]{1, A{outer{inner{1}, 2}, outer{inner{3}, 4}}} }
	h := mk()
	fmt.Println("leaf:", leaf(h, 10))
	fmt.Println("recv:", recv(h, 11))
	p := mk()
	recvPtr(&p, 12)
	fmt.Println("recvPtr:", p)
	fmt.Println("methodValue:", methodValue(h, 13))
	deferred(&p, 14)
	fmt.Println("deferred:", p)
	fmt.Println("sliceRecv:", sliceRecv([]A{mk().arr, mk().arr}, 15))
	fmt.Println("promoted:", promoted(embeds[A]{mk(), 5}, 16))
	fmt.Println("promotedPtr:", promotedPtr(ptrEmbeds[A]{&p}, 17))
	fmt.Println("arrayOf:", arrayOf([2]holder[A]{mk(), mk()}, 18))
	callResult(&p, 19)
	fmt.Println("callResult:", p)
	ss := []A{mk().arr, mk().arr}
	sliceCall(ss, 20)
	fmt.Println("sliceCall:", ss)
	mapPtr(map[string]*holder[A]{"a": &p}, 21)
	fmt.Println("mapPtr:", p)
	p.set(0, 22)
	p.incr(0)
	fmt.Println("method:", p)
	fmt.Println("original:", h)
}
