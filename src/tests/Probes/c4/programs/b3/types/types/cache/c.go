package cache

import types1 "example.com/b3/types/types"

type Driver interface {
	Error() string
	Storage() string
}
type D struct{ types1.T }

func (D) Storage() string { return "s" }
func (D) Error() string   { return "e" }
