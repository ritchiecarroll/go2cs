// Package w holds x's carrier over its OWN type parameter: an open T, whose element it cannot know.
package w

import "WitnessCrossModule/x"

type Cache[T x.Object] struct{ s x.Store[T] }

func (c *Cache[T]) Put(t T) { c.s.Add(t) }

func (c *Cache[T]) Names() []string { return c.s.Names() }

// Store hands out the carrier itself, so a caller can assert its Go type.
func (c *Cache[T]) Store() any { return c.s }
