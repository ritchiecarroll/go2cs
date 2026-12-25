package main

import "fmt"

type Handler interface{ Handle(s string) error }

type Outputter interface{ Output(s string) }

type HandlerOutputter interface {
	Handler
	Outputter
}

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

func pipe(next Handler) Handler {
	h, ok := next.(HandlerOutputter)
	if !ok {
		return next
	}
	r, err := NewRotating(h, 1)
	if err != nil {
		return next
	}
	return r
}

func main() {
	t := &text{}
	p := pipe(t)
	fmt.Println(p.Handle("x"), t.out)
	_, ok := p.(*Rotating[HandlerOutputter])
	fmt.Println(ok)
}
