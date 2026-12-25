// Package base declares a value type with a method, for another package to embed and to name.
package base

type Tag string

func (t Tag) Name() string { return "base " + string(t) }
