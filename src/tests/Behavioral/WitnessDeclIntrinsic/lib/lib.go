// Package lib is a library of generics that never instantiates them with a pointer itself (client-go's gentype and
// listers): only its importers do, so whether each is witnessed is decided from its declaration alone.
package lib

import "WitnessDeclIntrinsic/api"

// named is gentype's objectWithMeta: an unexported constraint of an exported generic type.
type named interface {
	comparable
	GetName() *string
}

// Client is a generic named type whose methods call T's.
type Client[T named] struct{ items []T }

func (c *Client[T]) Add(t T) { c.items = append(c.items, t) }

// Has is Go's == on T: pointer identity, not an equal pointee.
func (c *Client[T]) Has(t T) bool {
	for _, x := range c.items {
		if x == t {
			return true
		}
	}
	return false
}

func (c *Client[T]) Names() []string {
	var out []string
	for _, t := range c.items {
		out = append(out, *t.GetName())
	}
	return out
}

func NewClient[T named]() *Client[T] { return &Client[T]{} }

// Lister is constrained by ANOTHER package's interface, whose package declares no generics.
type Lister[T api.Object] struct{ items []T }

func (l *Lister[T]) First() string { return *l.items[0].GetName() }

func New[T api.Object](items ...T) *Lister[T] { return &Lister[T]{items: items} }
