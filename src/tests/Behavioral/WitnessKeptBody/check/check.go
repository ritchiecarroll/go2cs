// Package check is consistencydetector's role: a second library with exported generics under api.Object, so it
// declares its own witnesses for that interface.
package check

import "WitnessKeptBody/api"

// ListFunc is consistencydetector's ListFunc: a generic func type over the constraint.
type ListFunc[T api.Object] func() []T

// Names calls each listed item's method through the constraint.
func Names[T api.Object](list ListFunc[T]) []string {
	var out []string
	for _, t := range list() {
		out = append(out, t.GetName())
	}
	return out
}
