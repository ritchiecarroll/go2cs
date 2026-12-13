package lib

import (
	"WitnessCrossFamily/api"
	"WitnessCrossFamily/check"
)

// Client forwards its own T into check's carrier, whose witnesses another package declares.
type Client[T api.Object] struct{ S check.Store[T] }

func (c *Client[T]) Put(x T) { c.S.Add(x) }

func (c Client[T]) Store() check.Store[T] { return c.S }

func (c Client[T]) Boxed() any { return c.S }

// Make forwards its own T into check's function whose witness builds a type.
func Make[T api.Object](x T) any { return check.Wrap(x) }
