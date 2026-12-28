// Package dotted imports the second util package by a dot, and the first one by its name in another file (issue 135).
package dotted

import . "SameNamedPackageAliases/b/util"

// Taker takes a Kind of the second util package.
type Taker struct{ n int }

// NewTaker returns a Taker.
func NewTaker(n int) *Taker { return &Taker{n} }

// Take adds to k.
func (t *Taker) Take(k Kind) Kind { return k + Kind(t.n) }
