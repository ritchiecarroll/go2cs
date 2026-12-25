package lh

import "example.com/w1/lx"

type Rotating[H interface {
	lx.Handler
	lx.Outputter
}] struct {
	handler H
	n       int
}

func NewRotating[H interface {
	lx.Handler
	lx.Outputter
}](handler H, n int) (*Rotating[H], error) {
	r := &Rotating[H]{handler: handler, n: n}
	r.reopen()
	return r, nil
}

func (r *Rotating[H]) Handle(s string) error { return r.handler.Handle(s) }

func (r *Rotating[H]) reopen() { r.n++; r.handler.Output(r.n) }

func (r *Rotating[H]) Inner() H { return r.handler }

type Wrap func(lx.Handler) lx.Handler

func Pipe(n int) Wrap {
	return func(next lx.Handler) lx.Handler {
		h, ok := next.(lx.HandlerOutputter)

		if !ok {
			return next
		}

		r, err := NewRotating(h, n)

		if err != nil {
			return next
		}

		return r
	}
}
