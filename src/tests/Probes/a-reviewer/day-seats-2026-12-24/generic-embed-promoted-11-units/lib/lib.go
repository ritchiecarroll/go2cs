// Package lib holds a generic type that package main embeds.
package lib

type Cell[V any] struct{ V V }

func (c Cell[V]) Val() V   { return c.V }
func (c *Cell[V]) Set(v V) { c.V = v }

type Valuer interface{ Val() int }
