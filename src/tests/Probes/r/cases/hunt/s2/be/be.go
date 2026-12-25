package be

import "io"

type Info struct{ N int }

type Backend interface {
	Name() string
	All() map[string]io.Reader
}
