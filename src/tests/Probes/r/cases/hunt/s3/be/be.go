package be

import "io"

type Info struct{ N int }

type Backend interface {
	Name() string
	Hooks() []func(io.Reader) error
}
