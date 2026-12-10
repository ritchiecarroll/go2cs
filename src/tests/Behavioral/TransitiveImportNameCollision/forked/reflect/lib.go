// Package reflect is a fork named like the standard library package it builds on.
package reflect

import (
	"reflect"

	inner "TransitiveImportNameCollision/inner/reflect"
)

type Equalities map[reflect.Type]reflect.Value

func (e Equalities) Add(v any) Equalities {
	e[reflect.TypeOf(v)] = reflect.ValueOf(v)
	return e
}

func (e Equalities) Len() int { return len(e) }

// Eqs is keyed by a type whose Go name is not its member name in C#.
type Eqs map[inner.Equals]int

func (e Eqs) Sum() int {
	n := 0
	for k, v := range e {
		n += int(k) + v
	}
	return n
}
