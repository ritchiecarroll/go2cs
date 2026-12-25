package be

import "io"

// Backend's Load hands its reader to a function.
type Backend interface {
	Name() string
	Load(fn func(rd io.Reader) error) error
}
