package lib2

import "P3QA/lib"

// W embeds a struct that declares the method: the method is promoted, the field is two down.
type W struct {
	lib.S
	Extra int
}

func NewW(k string) W { return W{lib.NewS(k), 11} }

// WP embeds it through a pointer.
type WP struct {
	*lib.S
	Extra int
}

func NewWP(k string) *WP { s := lib.NewS(k); return &WP{&s, 12} }

// SD is defined over it: the method is gone, the field shows.
type SD lib.S

func NewSD(k string) SD { return SD(lib.NewS(k)) }
