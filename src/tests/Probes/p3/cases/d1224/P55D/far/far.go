package far

import "P55D/lib"

// An interface of a third package that holds lib's hidden method.
type Wide interface {
	lib.Locker
	Extra() string
}

type Impl struct{ lib.Door }

func (Impl) Extra() string { return "extra" }

// far's own hidden method of the same name: another method in Go.
type FarLocker interface{ lock() string }

type FarDoor struct{}

func (FarDoor) lock() string { return "far.lock" }

type HoldsFar struct{ FarLocker }

func UseFar(l FarLocker) string { return l.lock() }
