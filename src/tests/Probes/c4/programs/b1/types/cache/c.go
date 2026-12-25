package cache

import "example.com/b1/types"

type Driver interface {
	Error() string
	Storage() string
}
type D struct{ types.T }

func (D) Storage() string { return "s" }
func (D) Error() string   { return "e" }
