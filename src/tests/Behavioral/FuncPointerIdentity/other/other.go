// Package other holds functions and a method another package takes as values.
package other

import "reflect"

func Open() string { return "other" }

func Same[T any](x T) T { return x }

// Taken takes the values here.
func Taken() (func() string, func(int) int) { return Open, Same[int] }

type hidden[X any] struct{ V X }

func (h hidden[X]) H() int { return 7 }

type plain struct{}

func (plain) Plain() int { return 8 }

// Pub and Second promote methods of types the other package cannot name.
type Pub struct {
	hidden[int]
	plain
}

type Second struct{ hidden[string] }

// Label has a method whose value both packages take.
type Label string

func (l Label) Text() string { return string(l) }

func TextOf(l Label) uintptr { return reflect.ValueOf(l.Text).Pointer() }
