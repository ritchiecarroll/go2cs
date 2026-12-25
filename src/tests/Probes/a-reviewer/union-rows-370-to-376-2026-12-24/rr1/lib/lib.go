// Package lib has an interface, its alias, and a type that it converts to both.
package lib

type I interface{ M() string }

type A = I

type T struct{ N int }

func (t *T) M() string { return "lib.T" }

func AsI(t *T) I { return t }
func AsA(t *T) A { return t }
