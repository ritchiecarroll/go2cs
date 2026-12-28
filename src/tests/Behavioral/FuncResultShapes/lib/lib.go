// Package lib holds generic functions that the row calls from another package.
package lib

type Backend interface{ Name() string }

type Maker[B Backend] func(n string, k int) (B, error)

func Make[C any, B Backend](c C, f func(c C) (B, error)) (Backend, error) { return f(c) }

func Named[B Backend](f Maker[B]) Backend { b, _ := f("named", 4); return b }

func Spread[B Backend](f func(prefix string, n ...int) B) Backend { return f("spread", 1, 2, 3) }
