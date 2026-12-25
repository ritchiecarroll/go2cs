package lib

import "fmt"

type Sealer interface{ seal() }
type Namer interface{ Name() string }
type Both interface {
	Sealer
	Namer
}

type Loud struct{ N string }

func (l Loud) seal()        { fmt.Print(l.N, " sealed; ") }
func (l Loud) Name() string { return l.N }

// empty on purpose
type Quiet struct{}

func (Quiet) seal()        {}
func (Quiet) Name() string { return "quiet" }

type QuietP struct{ n int }

func (q *QuietP) seal() {}

type HoldsSealer struct{ Sealer }
type Deep struct{ HoldsSealer }

func Seal(s Sealer) string   { s.seal(); return "done" }
func SealBoth(b Both) string { b.seal(); return b.Name() }
