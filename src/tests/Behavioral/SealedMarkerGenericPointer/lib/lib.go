// Package lib seals its interfaces with unexported methods that do nothing.
package lib

import "fmt"

type Sealed interface{ sealed() }

type Named interface {
	Sealed
	Name() string
}

type T struct{}

func (T) sealed() {}

type Q struct{ C int }

func (q *Q) sealed() {}

func (q *Q) Name() string { return fmt.Sprint("q", q.C) }

// Never has no unexported method of the interface's.
type Never struct{ C int }

func IsSealed(v any) bool {
	_, ok := v.(Sealed)
	return ok
}

func Kind(v any) string {
	switch v := v.(type) {
	case Named:
		v.sealed()
		return "named " + v.Name()
	case Sealed:
		v.sealed()
		return "sealed"
	}
	return "open"
}

func Same(a, b any) bool { return a.(Sealed) == b.(Sealed) }
