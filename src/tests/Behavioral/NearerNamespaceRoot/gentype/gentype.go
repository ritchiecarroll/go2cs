package gentype

import "NearerNamespaceRoot/meta"

type objectWithMeta interface {
	comparable
	meta.Object
}

type Client[T objectWithMeta] struct {
	name string
	make func() T
}

type ClientWithList[T objectWithMeta, L meta.Object] struct {
	*Client[T]
	list func() L
}

func NewClientWithList[T objectWithMeta, L meta.Object](name string, make func() T, list func() L) *ClientWithList[T, L] {
	return &ClientWithList[T, L]{&Client[T]{name, make}, list}
}

func (c *Client[T]) Get() (T, string) { v := c.make(); return v, c.name + v.GetName() }

func (c *ClientWithList[T, L]) List() (L, string) { v := c.list(); return v, c.name + v.GetName() }

// Pair has no constraint with a method, so its instantiations take no witness.
type Pair[A, B any] struct {
	First  A
	Second B
}
