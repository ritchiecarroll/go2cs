// Package lib has an unconstrained pair and a pair under a constraint of basic types.
package lib

type Basic interface{ ~int | ~string }

func Make[T any](v T) any { return &struct{ V T }{v} }

func Ask[E any](a any) bool { _, ok := a.(*struct{ V E }); return ok }

func MakeB[T Basic](v T) any { return &struct{ B T }{v} }

func AskB[E Basic](a any) (E, bool) {
	p, ok := a.(*struct{ B E })
	if !ok {
		var z E
		return z, false
	}
	return p.B, true
}

// Both makes and asks in one function.
func Both[T any](v T) bool {
	var a any = &struct{ W T }{v}
	_, ok := a.(*struct{ W T })
	return ok
}
