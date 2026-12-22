// Package aliased has aliases and type parameters of the names.
package aliased

import "errors"

// Action and Exception are aliases, of types that are no delegate and no exception.
type (
	Action    = int
	Exception = error
)

// Count runs f n times.
func Count(n Action, f func()) (err Exception) {
	defer func() {
		if recover() != nil {
			err = errors.New("count recovered")
		}
	}()
	for range n {
		f()
	}
	return nil
}

// Call has a type parameter of the name.
func Call[Action any](v Action, f func(), g func(Action) Action) Action {
	defer f()
	return g(v)
}
