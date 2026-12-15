// Package vslib is major version 3 of the vslib module: its import path ends in /v3 and the package
// is named for the parent segment, as go.yaml.in/yaml/v3 is `package yaml`.
package vslib

// Rand carries a seed; the type has one name in both majors.
type Rand struct{ n int }

func New(n int) *Rand { return &Rand{n: n} }

func (r *Rand) Major() string { return "vslib/v3" }

func (r *Rand) N() int { return r.n * 3 }

// Loaded is set by the package's init, so an importer's init hook names this major's own class.
var Loaded string

func init() { Loaded = "vslib/v3 loaded" }
