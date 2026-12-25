// Package glib declares a struct a consumer embeds.
package glib

type Box struct {
	V int
	N int
}

func (b Box) Name() string { return "lib.Box" }
func (b *Box) Bump()       { b.N++ }
