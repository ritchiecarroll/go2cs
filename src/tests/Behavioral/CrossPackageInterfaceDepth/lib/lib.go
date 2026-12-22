// Package lib has an interface, and structs that hold it at several depths.
package lib

type Namer interface{ Name() string }

// Fixed is a Namer.
type Fixed string

func (f Fixed) Name() string { return string(f) }

// One has Name from the interface it embeds, and Two one level further down.
type One struct{ Namer }
type Two struct{ One }

type hidden struct{ Namer }

// Hidden has it from a field this package does not export.
type Hidden struct{ hidden }

func NewHidden(name string) Hidden { return Hidden{hidden{Fixed(name)}} }

// Call is a call through the interface.
func Call(n Namer) string { return n.Name() }

// Ask is a call through an assertion.
func Ask(value any) string {
	if n, ok := value.(Namer); ok {
		return n.Name()
	}
	return "no"
}
