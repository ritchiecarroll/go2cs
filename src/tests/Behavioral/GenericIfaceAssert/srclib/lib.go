// Package genericifacesrc supplies the cross-package halves of GenericIfaceAssert: a type that satisfies the
// main package's generic interface without either package naming the pair, and a generic interface of its own.
package genericifacesrc

// Ticker satisfies main.Source[int] structurally; nothing converts it to that interface.
type Ticker struct{ N int }

func (t Ticker) Next() int    { return t.N }
func (t Ticker) Name() string { return "ticker" }

// Keyed is a generic interface declared here and asserted against in main.
type Keyed[K any] interface {
	Key() K
}

// NewTicker returns a Ticker boxed in an interface, so the dynamic type reaches main only at run time.
func NewTicker(n int) any { return Ticker{N: n} }
