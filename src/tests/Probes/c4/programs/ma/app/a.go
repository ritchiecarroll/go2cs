package app

import "example.com/ma/lib"

type Option interface{ lib.Handler }
type Cache interface {
	Close() error
	Len() int
}
type C struct{ N int }

func (c C) Close() error { return nil }
func (c C) Len() int     { return c.N }
