package main

import "fmt"

type Conn struct{ n int }
type Session struct{ *Conn }
type Handler struct{ Session }

func main() {
	h := Handler{Session{&Conn{1}}}
	old := h.Conn
	p := &h.n
	h.Conn = &Conn{5}
	*p = 9
	fmt.Println(old.n, h.n)
}
