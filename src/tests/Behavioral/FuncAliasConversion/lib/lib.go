// Package lib declares func types: aliases of unnamed ones, and a defined one.
package lib

type Handler = func(string) string
type Named func(string) string
type Pair = func(int, ...string) (int, error)

func Use(h Handler) string { return h("used") }
