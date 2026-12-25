// Package lib has a struct with an empty unexported method of its own over the one of the interface it embeds.
package lib

import "fmt"

type Sealer interface{ seal() }

type Door struct{ N string }

func (d Door) seal() { fmt.Print(d.N, " sealed ") }

type Quiet struct{ Sealer }

func (Quiet) seal() {}

func Seal(s Sealer) string {
	s.seal()
	return "done"
}
