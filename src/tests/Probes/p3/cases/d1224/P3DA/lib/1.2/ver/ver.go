// Package ver sits under an element that starts with a digit and has a digit after its dot.
package ver

import "P3DA/lib/42wim/sig"

type Tagged struct {
	sig.Key
	Tag string
}

func New(id, tag string) Tagged { return Tagged{sig.Key{ID: id}, tag} }

func (t Tagged) Name() string { return t.Tag + ":" + t.ID }
