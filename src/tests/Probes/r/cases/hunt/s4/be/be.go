package be

import "io"

type Info struct{ N int }

type Backend interface {
	Name() string
	Open() func() (io.Reader, error)
}
