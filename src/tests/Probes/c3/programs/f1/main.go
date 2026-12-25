package main

import "fmt"

type Conn struct{ n int }
type Session struct{ *Conn }
type Handler struct{ Session }

func count(h *Handler) *int { return &h.n } // the address of a field of *h.Conn

func main() {
	old := &Conn{n: 1}
	h := &Handler{Session{old}}
	p := count(h)
	fmt.Println(p == &old.n)
	h.Conn = &Conn{n: 2} // p still points into old
	*p = 10
	fmt.Println(old.n, h.n)
}
