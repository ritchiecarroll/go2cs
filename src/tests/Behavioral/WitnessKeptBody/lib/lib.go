// Package lib is gentype's and tools/cache's role: exported generics kept from their declarations alone, whose bodies
// convert a witnessed value to an interface, hand a witnessed parameter to an unexported generic, forward one into
// another library's generic, and instantiate one with the interface itself.
package lib

import (
	"WitnessKeptBody/api"
	"WitnessKeptBody/check"
)

// named is gentype's objectWithMeta: an unexported constraint that embeds the other package's interface.
type named interface {
	comparable
	api.Object
}

// lister is gentype's alsoLister: unexported, never instantiated with a pointer in this package, and handed
// Client's own type parameters.
type lister[T named, L api.Object] struct{ list L }

func (l *lister[T, L]) ListName() string { return l.list.GetName() }

// Client embeds lister and hands it its T and L.
type Client[T named, L api.Object] struct {
	lister[T, L]
	items []T
}

func NewClient[T named, L api.Object](list L, items ...T) *Client[T, L] {
	return &Client[T, L]{lister: lister[T, L]{list: list}, items: items}
}

// Objects converts each witnessed value to the interface: Go's dynamic type is still *Pod.
func (c *Client[T, L]) Objects() []api.Object {
	var out []api.Object
	for _, t := range c.items {
		out = append(out, t)
	}
	return out
}

// First returns the witnessed value as the interface.
func (c *Client[T, L]) First() api.Object { return c.items[0] }

// Views converts a witnessed value to the interface at every other position Go converts at.
func (c *Client[T, L]) Views() []string {
	t := c.items[1]
	var a api.Object = t
	var b api.Object
	b = t
	explicit := api.Object(t)
	lit := []api.Object{t}
	m := map[string]api.Object{"k": t}
	ch := make(chan api.Object, 1)
	ch <- t
	return []string{a.GetName(), b.GetName(), explicit.GetName(), lit[0].GetName(), m["k"].GetName(), (<-ch).GetName(), nameOf(t)}
}

func nameOf(o api.Object) string { return o.GetName() }

// names is tools/cache's checkWatchListDataConsistencyIfRequested: unexported, forwarding its T into check's generic,
// which declares its own witnesses for api.Object.
func names[T api.Object](list check.ListFunc[T]) []string { return check.Names(list) }

// ObjectNames instantiates names with the interface itself.
func ObjectNames(objs []api.Object) []string { return names(func() []api.Object { return objs }) }

// PodNames instantiates it with a pointer.
func PodNames(pods []*api.Pod) []string { return names(func() []*api.Pod { return pods }) }
