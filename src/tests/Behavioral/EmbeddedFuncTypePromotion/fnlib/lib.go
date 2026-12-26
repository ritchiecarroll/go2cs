package fnlib

// Handler is a named func type with methods, in another package than the struct that embeds it.
type Handler func(x int) int

func (h Handler) Serve(x int) int { return h(x) * 10 }

func (h Handler) Twice(x int) int { return h(h(x)) }

// Server is satisfied by any struct that embeds a Handler.
type Server interface {
	Serve(x int) int
}

// Named, NamedOf and NamedMap have one method of the same name.
type Named func() int

func (n Named) Name() string { return "Named" }

type NamedOf[T any] func() T

func (n NamedOf[T]) Name() string { return "NamedOf" }

type NamedMap map[string]int

func (n NamedMap) Name() string { return "NamedMap" }

// Deep promotes Named's method one level up.
type Deep struct{ Named }
