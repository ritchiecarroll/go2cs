package rotate

import "WitnessTypeOwnConstraint/api"

// Rotating and its constructor write one constraint in place, each for itself, and Pipe hands them an interface that has
// the methods without embedding either.
type Rotating[H interface {
	api.Handler
	api.Outputter
}] struct {
	handler H
	n       int
}

func NewRotating[H interface {
	api.Handler
	api.Outputter
}](handler H, n int) (*Rotating[H], error) {
	r := &Rotating[H]{handler: handler, n: n}
	r.reopen()
	return r, nil
}

func (r *Rotating[H]) Handle(s string) error { return r.handler.Handle(s) }

func (r *Rotating[H]) reopen() { r.n++; r.handler.Output(r.n) }

func (r *Rotating[H]) Inner() H { return r.handler }

type Wrap func(api.Handler) api.Handler

func Pipe(n int) Wrap {
	return func(next api.Handler) api.Handler {
		h, ok := next.(api.HandlerOutputter)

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
