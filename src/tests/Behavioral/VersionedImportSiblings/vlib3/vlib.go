// Package vlib is major version 3 of the vlib module: its import path ends in /v3 and the package
// is named for the parent segment, as go.yaml.in/yaml/v3 is `package yaml`.
package vlib

// Rand carries a seed; the type has one name in both majors.
type Rand struct{ n int }

func New(n int) *Rand { return &Rand{n: n} }

func (r *Rand) Major() string { return "vlib/v3" }

func (r *Rand) N() int { return r.n * 3 }
