package event

import "fmt"

type Handler interface{ Handle(Event) error }
type HandlerFunc func(Event) error

func (f HandlerFunc) Handle(e Event) error { return f(e) }

type Event struct {
	Name string
	Args []any
	next *Event
}
type Bus struct {
	hs map[string][]Handler
	Middleware
}
type Middleware func(Handler) Handler

func Chain(ms ...Middleware) Middleware {
	return func(h Handler) Handler {
		for i := len(ms) - 1; i >= 0; i-- {
			h = ms[i](h)
		}
		return h
	}
}
func (b *Bus) On(n string, h Handler) *Bus {
	if b.hs == nil {
		b.hs = make(map[string][]Handler)
	}
	if b.Middleware != nil {
		h = b.Middleware(h)
	}
	b.hs[n] = append(b.hs[n], h)
	return b
}
func (b *Bus) OnFunc(n string, f func(Event) error) *Bus { return b.On(n, HandlerFunc(f)) }
func (b *Bus) Emit(n string, a ...any) (err error) {
	for i, h := range b.hs[n] {
		func() {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("handler %d: %v", i, r)
				}
			}()
			if e := h.Handle(Event{Name: n, Args: a}); e != nil {
				err = e
			}
		}()
	}
	return
}

type Visitor interface {
	Visit(n Node) (w Visitor)
}
type Node interface{ node() }
type (
	Leaf  struct{ V int }
	Inner struct{ Kids []Node }
)

func (Leaf) node()   {}
func (*Inner) node() {}
func Walk(v Visitor, n Node) {
	if v = v.Visit(n); v == nil {
		return
	}
	if in, ok := n.(*Inner); ok {
		for _, k := range in.Kids {
			Walk(v, k)
		}
	}
	v.Visit(nil)
}
