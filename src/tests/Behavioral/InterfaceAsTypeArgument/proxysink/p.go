// Package proxysink is httprc's: a constraint that is a generic interface, and a generic type under it.
package proxysink

import "context"

type Backend[T any] interface{ Put(context.Context, T) }

type Proxy[T any] struct {
	backend Backend[T]
	queue   []T
}

func New[T any](b Backend[T]) *Proxy[T] { return &Proxy[T]{backend: b} }

func (p *Proxy[T]) Put(ctx context.Context, v T) { p.queue = append(p.queue, v) }

func (p *Proxy[T]) Run(ctx context.Context) int {
	for _, v := range p.queue {
		p.backend.Put(ctx, v)
	}
	n := len(p.queue)
	p.queue = nil
	return n
}
