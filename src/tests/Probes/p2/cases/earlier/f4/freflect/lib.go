// Package reflect is a fork named like the standard library package it builds on.
package reflect

import "reflect"

type Equalities map[reflect.Type]reflect.Value

func (e Equalities) Len() int { return len(e) }
