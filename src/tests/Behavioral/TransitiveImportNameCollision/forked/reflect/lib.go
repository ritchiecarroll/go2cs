// Package reflect is a fork named like the standard library package it builds on.
package reflect

import "reflect"

type Equalities map[reflect.Type]reflect.Value

func (e Equalities) Add(v any) Equalities {
	e[reflect.TypeOf(v)] = reflect.ValueOf(v)
	return e
}

func (e Equalities) Len() int { return len(e) }
