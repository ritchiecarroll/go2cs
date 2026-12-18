// Package lib holds the foreign half of PromotedPointerEmbedUnexportedTail: exported types that embed an UNEXPORTED
// struct by value, whose methods have POINTER receivers. client-go's gentype has this shape: ClientWithListAndApply[T,
// L, C] embeds alsoLister[T, L] by value, and List is `func (l *alsoLister[T, L]) List(...)`.
package lib

import "PromotedPointerEmbedUnexportedTail/far"

// lister is the unexported value embed of the generic arm.
type lister[T any] struct{ items []T }

func (l *lister[T]) Add(v T)    { l.items = append(l.items, v) }
func (l *lister[T]) List() []T  { return l.items }
func (l *lister[T]) Count() int { return len(l.items) }

// Client is the exported generic type the other package embeds by POINTER.
type Client[T any] struct {
	lister[T]
	Name string
}

func NewClient[T any](name string) *Client[T] { return &Client[T]{Name: name} }

// counter is the unexported value embed of the non-generic arm.
type counter struct{ n int }

func (c *counter) Bump() int { c.n++; return c.n }

// Read is a VALUE-receiver method of the same unexported embed.
func (c counter) Read() int { return c.n }

// Plain is the non-generic arm's exported type.
type Plain struct{ counter }

// Deep reaches counter two value hops below the pointer embed: Deep -> mid (unexported) -> counter (unexported).
type mid struct{ counter }

type Deep struct{ mid }

// Tally is the control: an EXPORTED value embed with a pointer-receiver method, which the spelled path reaches.
type Tally struct{ total int }

func (t *Tally) Plus(n int) int { t.total += n; return t.total }

type Open struct{ Tally }

// Outer reaches counter through an EXPORTED value hop first: Outer -> Inner -> counter.
type Inner struct{ counter }

type Outer struct{ Inner }

// Rev has the unexported hop first and the exported one after it: Rev -> wrap -> Tally.
type wrap struct{ Tally }

type Rev struct{ wrap }

// Third embeds another package's exported type, whose methods come from that package's unexported embed.
type Third struct{ far.Shell }
