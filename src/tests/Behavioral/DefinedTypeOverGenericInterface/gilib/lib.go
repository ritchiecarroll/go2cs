// Package gilib declares a generic interface and a defined type over one of its instantiations, the shape of
// client-go workqueue's `type RateLimiter TypedRateLimiter[any]`, for DefinedTypeOverGenericInterface.
package gilib

type TypedLimiter[T any] interface {
	When(item T) int
	Forget(item T)
}

// Limiter is a defined type over an instantiation of a generic interface, declared in this package.
type Limiter TypedLimiter[any]

type Counter[T comparable] struct{ seen map[T]int }

func NewCounter[T comparable]() *Counter[T] { return &Counter[T]{seen: map[T]int{}} }

func (c *Counter[T]) When(item T) int {
	c.seen[item]++
	return c.seen[item]
}

func (c *Counter[T]) Forget(item T) { delete(c.seen, item) }

func NewLimiter() Limiter { return NewCounter[any]() }
