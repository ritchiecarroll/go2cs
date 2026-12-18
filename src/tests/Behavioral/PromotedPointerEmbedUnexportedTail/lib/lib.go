// Package lib holds the foreign half of PromotedPointerEmbedUnexportedTail: exported types that embed an UNEXPORTED
// struct by value, whose methods have POINTER receivers. client-go's gentype has this shape: ClientWithListAndApply[T,
// L, C] embeds alsoLister[T, L] by value, and List is `func (l *alsoLister[T, L]) List(...)`.
package lib

import (
	"fmt"

	"PromotedPointerEmbedUnexportedTail/far"
)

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

// Show prints the receiver it was called on: a deferred call binds a copy of it at the defer statement.
func (c counter) Show() { fmt.Println("show", c.n) }

// Plain is the non-generic arm's exported type.
type Plain struct{ counter }

// Deep reaches counter two value hops below the pointer embed: Deep -> mid (unexported) -> counter (unexported).
type mid struct{ counter }

type Deep struct{ mid }

// Tally is the control: an EXPORTED value embed with a pointer-receiver method, which the spelled path reaches.
type Tally struct{ total int }

func (t *Tally) Plus(n int) int { t.total += n; return t.total }

// Total is Tally's VALUE-receiver method.
func (t Tally) Total() int { return t.total }

// Report prints the Tally it was called on; Send sends its total. A deferred or spawned call binds a copy.
func (t Tally) Report()           { fmt.Println("report", t.total) }
func (t Tally) Send(c chan<- int) { c <- t.total }

type Open struct{ Tally }

// Outer reaches counter through an EXPORTED value hop first: Outer -> Inner -> counter.
type Inner struct{ counter }

type Outer struct{ Inner }

// Rev has the unexported hop first and the exported one after it: Rev -> wrap -> Tally.
type wrap struct{ Tally }

type Rev struct{ wrap }

// Third embeds another package's exported type, whose methods come from that package's unexported embed.
type Third struct{ far.Shell }

// PtrIn embeds its unexported embed by POINTER: a method value of counter's Read copies *counter at binding.
type PtrIn struct{ *counter }

func NewPtrIn() *PtrIn { return &PtrIn{&counter{}} }

// Chain has an unexported value hop and then an exported POINTER embed: Chain -> link -> *Tally.
type link struct{ *Tally }

type Chain struct{ link }

func NewChain() *Chain { return &Chain{link{&Tally{}}} }

// grid holds an array, so the copy a method value binds must not share its cells.
type grid struct{ cells [2]int }

func (g *grid) Set(i, v int) { g.cells[i] = v }
func (g grid) Sum() int      { return g.cells[0] + g.cells[1] }

type GridIn struct{ *grid }

func NewGridIn() *GridIn { return &GridIn{&grid{}} }

// Chain2's unexported hop is itself the POINTER, and an exported value field follows it: Chain2 -> *link2 -> Tally.
type link2 struct{ Tally }

type Chain2 struct{ *link2 }

func NewChain2() *Chain2 { return &Chain2{&link2{}} }

// Board reaches an exported ARRAY-holding struct past an unexported hop: Board -> gate -> *Cells.
type Cells struct{ cells [2]int }

func (c *Cells) Put(i, v int) { c.cells[i] = v }
func (c Cells) Both() int     { return c.cells[0] + c.cells[1] }

type gate struct{ *Cells }

type Board struct{ gate }

func NewBoard() *Board { return &Board{gate{&Cells{}}} }
