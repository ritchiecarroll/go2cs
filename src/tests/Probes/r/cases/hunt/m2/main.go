package main

import "fmt"

type Handler interface{ Handle(s string) error }

type Outputter interface{ Output(s string) }

type text struct{ out []string }

func (t *text) Handle(s string) error { t.out = append(t.out, "h:"+s); return nil }
func (t *text) Output(s string)       { t.out = append(t.out, "o:"+s) }

type Rotating[H interface {
	Handler
	Outputter
}] struct {
	handler H
	n       int
}

func NewRotating[H interface {
	Handler
	Outputter
}](h H, n int) (*Rotating[H], error) {
	h.Output("new")
	return &Rotating[H]{handler: h, n: n}, nil
}

func (r *Rotating[H]) Handle(s string) error { r.n++; return r.handler.Handle(s) }

func main() {
	t := &text{}
	r, _ := NewRotating(t, 1)
	fmt.Println(r.Handle("x"), t.out, r.n)
}
