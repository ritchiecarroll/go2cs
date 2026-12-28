// Package inner declares types that only this module can name.
package inner

type Event struct{ N int }

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

type Events = Pair[string, Event]
