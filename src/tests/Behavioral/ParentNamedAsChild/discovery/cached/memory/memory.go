// Package memory is named as its directory is.
package memory

import "errors"

// ErrMissing is this package's own.
var ErrMissing = errors.New("missing below")

// Item is a key with its value.
type Item struct{ Key, Value string }

// Store holds values by key. Its zero value is ready to use.
type Store struct{ items map[string]string }

// New makes an empty store.
func New() *Store { return &Store{} }

// Put stores a value.
func (s *Store) Put(key, value string) {
	if s.items == nil {
		s.items = map[string]string{}
	}

	s.items[key] = value
}

// Get answers a value.
func (s *Store) Get(key string) string { return s.items[key] }

// Items lists what the store holds.
func (s *Store) Items() []Item {
	var items []Item

	for k, v := range s.items {
		items = append(items, Item{Key: k, Value: v})
	}

	return items
}
