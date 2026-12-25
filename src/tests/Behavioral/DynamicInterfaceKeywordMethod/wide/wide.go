// Package wide has interfaces that share a sealing method named like a C# keyword.
package wide

import "fmt"

type Gate interface {
	Title() string
	lock() string
}

type Door struct{ N string }

func (d Door) Title() string { return d.N }
func (d Door) lock() string  { return d.N + ".lock" }
func (d Door) seal()         { fmt.Print(d.N, " sealed ") }
func (d Door) More() string  { return d.N + " more" }

type Holds struct{ Gate }

// Wide has Gate from an interface it embeds.
type Wide interface {
	Gate
	seal()
	More() string
}

type HoldsWide struct{ Wide }

// NamedWide has Wide from HoldsWide, which it is defined over.
type NamedWide HoldsWide

type (
	Locker interface{ lock() string }
	Titler interface{ Title() string }
	Sealer interface{ seal() }

	HoldsLocker struct{ Locker }
	HoldsTitler struct{ Titler }
	HoldsSealer struct{ Sealer }

	// NamedLocker is defined over a struct of one of Gate's methods.
	NamedLocker HoldsLocker
	// HoldsMore has the method two embeds down.
	HoldsMore struct{ HoldsLocker }
)

// Unsealed has an empty seal of its own over the one of the interface it embeds.
type Unsealed struct{ Sealer }

func (Unsealed) seal() {}

func Use(g Gate) string { return g.Title() + " " + g.lock() }

func UseWide(w Wide) string {
	w.seal()
	return Use(w) + " " + w.More()
}

func Ask(v any) string {
	if g, ok := v.(Gate); ok {
		return "gate " + g.lock()
	}

	return "none"
}
