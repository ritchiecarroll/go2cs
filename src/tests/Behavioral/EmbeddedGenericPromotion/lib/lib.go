// Package lib holds a generic struct whose methods are promoted into structs of another package.
package lib

import (
	"fmt"
	"sync"
)

// Indexer is generic; its value-receiver methods are promoted through an embedding of an instantiation.
type Indexer[T any] struct {
	items []T
	ns    string
	Label string
}

// New builds an Indexer over items.
func New[T any](ns string, items ...T) Indexer[T] {
	return Indexer[T]{items: items, ns: ns, Label: "label:" + ns}
}

// Add appends an item: a pointer-receiver method of the generic struct.
func (r *Indexer[T]) Add(v T) { r.items = append(r.items, v) }

// List returns every item.
func (r Indexer[T]) List(prefix string) (ret []T, err error) { return r.items, nil }

// Get returns item i, or an error naming the namespace.
func (r Indexer[T]) Get(i int) (T, error) {
	if i < len(r.items) {
		return r.items[i], nil
	}
	var zero T
	return zero, fmt.Errorf("%s: no item %d", r.ns, i)
}

// Object is the shape of the constraint client-go's ResourceIndexer carries (runtime.Object), cut to one method.
type Object interface{ Kind() string }

// Kinds is generic under that constraint.
type Kinds[T Object] struct{ items []T }

// NewKinds builds a Kinds over items.
func NewKinds[T Object](items ...T) Kinds[T] { return Kinds[T]{items: items} }

// KindNames returns each item's kind.
func (k Kinds[T]) KindNames() []string {
	out := make([]string, len(k.items))
	for i, item := range k.items {
		out[i] = item.Kind()
	}
	return out
}

// Guard holds a third package's pointer-receiver methods one level down.
type Guard struct{ sync.RWMutex }

// Box has a pointer-receiver method that keeps the address of its field, Val a value-receiver one.
type Box struct{ S string }

var last *string

func (b *Box) Decode() string {
	last = &b.S
	return "Box " + *last
}

type Val struct{ S string }

func (v Val) Encode() string { return "Val " + v.S }
