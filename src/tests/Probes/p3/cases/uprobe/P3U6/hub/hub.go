// Package hub is a third package with a seal and a tag of its own.
package hub

import "go2cs/P3U6/lib"

type Sealer interface{ seal() string }

type Mid struct{ lib.Sealed }

func (Mid) seal() string { return "hub" }

type Top struct{ *Mid }

type Wide[T any] struct {
	lib.Sealed
	Item T
}

func (Wide[T]) seal() string { return "hub wide" }

func Seal(s Sealer) string { return s.seal() }

func Ask(value any) string {
	if s, ok := value.(Sealer); ok {
		return s.seal()
	}
	return "no"
}

type Thing struct{ Name string }

func (t Thing) seal() string { return "hub thing " + t.Name }

type Dual struct {
	lib.Sealed
	Thing
}
