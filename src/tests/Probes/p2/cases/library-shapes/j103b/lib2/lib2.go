package lib2

import "example.com/probe/lib"

type Wide interface {
	lib.Sealed
	Wide() int
}

type Third interface {
	lib.Sealed
	Three() int
}

type T struct{ lib.Seal }

func (T) Three() int { return 3 }

func Is(v any) (r string) {
	if t, ok := v.(Third); ok {
		r = "third " + lib.Use(t)
	}
	return
}
