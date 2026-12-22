// Package lib holds generic structs whose methods come from what they embed.
package lib

import (
	"sync"
	"time"
)

// Guarded promotes sync.Mutex's methods, of a third package.
type Guarded[K comparable, V any] struct {
	sync.Mutex
	Items map[K]V
}

// Stamp promotes time.Duration's methods, value receivers.
type Stamp[T any] struct {
	time.Duration
	Tag T
}

// Base is this package's own; Named promotes its pointer method.
type Base struct{ n int }

func (b *Base) Next() int { b.n++; return b.n }

type Named[T any] struct {
	Base
	Value T
}

// Own declares its methods itself.
type Own[T any] struct{ Value T }

func (o *Own[T]) Next() int { return 100 }

// holder is not exported, so another package reaches its methods through Defined's own.
type holder[T any] struct{ v T }

func (h *holder[T]) Set(v T) { h.v = v }

func (h holder[T]) Value() T { return h.v }

type source[T any] struct {
	holder[T]
	*Base
	Tag T
}

// Defined is a generic type defined over another: it has the methods source's embedded fields have.
type Defined[T any] source[T]

// NewDefined builds one.
func NewDefined[T any](tag T) *Defined[T] { return &Defined[T]{Base: &Base{}, Tag: tag} }
