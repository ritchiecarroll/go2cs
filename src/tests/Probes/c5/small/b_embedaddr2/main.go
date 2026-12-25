package main

import "fmt"
import "sync/atomic"

type Conn struct {
	n       int
	counter atomic.Int64
}
type Session struct{ *Conn }
type Handler struct{ Session }

func (h *Handler) run(c *Conn) { defer h.counter.Add(1); h.Conn = c }
func main() {
	a, b := &Conn{}, &Conn{}
	h := &Handler{Session{a}}
	h.run(b)
	fmt.Println(a.counter.Load(), b.counter.Load())
	f := h.counter.Add
	h.Conn = a
	f(5)
	fmt.Println(a.counter.Load(), b.counter.Load())
	p := &h.n
	q := &h.Session.n
	h.Conn = b
	*p, *q = 3, 4
	fmt.Println(a.n, b.n)
}
