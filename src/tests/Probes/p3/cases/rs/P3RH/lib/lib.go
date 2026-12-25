package lib

import (
	"fmt"

	"P3RH/base"
)

type Marker[U any] interface{ Name() string }

type GFar[E any] struct {
	base.Tag
	E E
}

type Marked[T Marker[U], U any] struct {
	V T
	U U
}

func (m Marked[T, U]) Name() string { return fmt.Sprint(m.V.Name(), "/", m.U) }

func NameOf[T Marker[U], U any](t T, u U) string { return fmt.Sprint(t.Name(), " ", u) }

func Run() string {
	return NameOf(GFar[int]{base.Tag("gfar"), 1}, 1) + " " + Marked[GFar[bool], string]{GFar[bool]{"g", true}, "s"}.Name()
}
