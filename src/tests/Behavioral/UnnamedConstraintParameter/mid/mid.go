// Package mid declares generic structs whose methods come from the embeds of a third package.
package mid

import "UnnamedConstraintParameter/base"

type Far[E any] struct {
	base.Tag
	E E
}
type FarG[E any] struct{ base.G[E] }
type FarN[E any] struct {
	base.Namer
	E E
}

type FarHid[E any] struct {
	base.Hid
	E E
}
type FarLow[E any] struct {
	base.Low
	E E
}
type FarFar[E any] struct{ FarHid[E] }
