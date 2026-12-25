package lib

import (
	"fmt"

	"P3RG/base"
)

type Marker[U any] interface{ Name() string }

type GFar[E any] struct {
	base.Tag
	E E
}

func NameOf[T Marker[U], U any](t T, u U) string { return fmt.Sprint(t.Name(), " ", u) }

func Run() string { return NameOf(GFar[int]{base.Tag("gfar"), 1}, 1) }
