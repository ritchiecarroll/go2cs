// Package memory is named unlike its directory, cached, and as the directory below it.
package memory

import (
	"errors"

	below "ParentNamedAsChild/discovery/cached/memory"
)

// ErrMissing is this package's own.
var ErrMissing = errors.New("missing above")

// Item has the name of a type of the package below.
type Item struct{ Key, Value string }

// Get answers the value for the item's key.
func (i Item) Get(key string) string {
	if key == i.Key {
		return i.Value
	}

	return ""
}

// Lower is a type of the package below, under a name of this one.
type Lower = below.Item

// Store has the name and the methods of a type of the package below.
type Store struct{ items map[string]string }

// New makes an empty store.
func New() *Store { return &Store{items: map[string]string{}} }

// Put stores a value.
func (s *Store) Put(key, value string) { s.items[key] = value }

// Get answers a value.
func (s *Store) Get(key string) string { return s.items[key] }

// Below makes a store of the package below.
func Below() *below.Store {
	s := below.New()
	s.Put("from above", "below, made above")

	return s
}

// Copy copies a store of the package below into items of this one.
func Copy(s *below.Store) []Item {
	var items []Item

	for _, i := range s.Items() {
		items = append(items, Item{Key: i.Key, Value: i.Value})
	}

	return items
}

// Map is generic over a type of its caller.
func Map[T any](f func(Item) T, items ...Item) []T {
	var out []T

	for _, i := range items {
		out = append(out, f(i))
	}

	return out
}
