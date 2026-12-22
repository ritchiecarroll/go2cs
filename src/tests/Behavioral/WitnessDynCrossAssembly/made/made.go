// Package made instantiates its own generic with a value type of another package and hands the instance out, so its
// importer names the same Go type from the outside.
package made

import "WitnessDynCrossAssembly/elem"

// Named is this package's own constraint.
type Named interface{ Label() string }

// Shelf calls T's method, so it carries a witness in its identity.
type Shelf[T Named] struct{ items []T }

func (s *Shelf[T]) Add(t T) { s.items = append(s.items, t) }

func (s *Shelf[T]) Labels() []string {
	var out []string
	for _, t := range s.items {
		out = append(out, t.Label())
	}
	return out
}

type own struct{ s string }

func (o *own) Label() string { return "*" + o.s }

// Make instantiates Shelf with elem's value type, beside a pointer of this package.
func Make() (*Shelf[elem.Val], []string) {
	var p Shelf[*own]
	p.Add(&own{"own"})
	s := &Shelf[elem.Val]{}
	s.Add(elem.Val{N: "made"})
	return s, p.Labels()
}
