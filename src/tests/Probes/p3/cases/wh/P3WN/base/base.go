// Package base declares a value type whose method settles a constraint of another package.
package base

type Box struct{ N int }

func (b Box) Get() int { return b.N }
