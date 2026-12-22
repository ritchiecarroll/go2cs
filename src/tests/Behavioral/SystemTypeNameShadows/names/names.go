// Package names declares types named like the framework types a func type and a deferring function are written with.
package names

import "fmt"

// Action shares its name with the delegate of a func().
type Action struct{ Name string }

// Run takes a func() beside an Action.
func (a Action) Run(f func()) string {
	f()
	return "ran " + a.Name
}

// Exception shares its name with the type a frame catches.
type Exception struct{ Reason string }

func (e *Exception) Error() string { return e.Reason }

// Func shares its name and its type-parameter count with the delegate of a func() T.
type Func[T any] struct{ Value T }

// Get returns a func() T that reads f.
func (f Func[T]) Get() func() T { return func() T { return f.Value } }

// Guard recovers into an Exception.
func Guard(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = &Exception{fmt.Sprint("guarded ", r)}
		}
	}()
	f()
	return nil
}
