package cache

import "example.com/a1/types"

type Driver interface {
	types.Oops
	Storage() string
}
type D struct{ types.Oops }

func (D) Storage() string { return "s" }
