package lib

import "errors"

// Object is a method-set constraint, as client-go's runtime.Object is for CheckDataConsistency.
type Object interface{ Kind() string }

// Source carries the list function in a field, so no func value is passed at the witnessed position.
type Source[T Object] struct {
	List func() (T, error)
}

// Check stores a call's (T, error) into an Object slot by tuple assignment.
func Check[T Object](s Source[T]) string {
	var list Object
	var err error
	list, err = s.List()
	if err != nil {
		return "err: " + err.Error()
	}
	if list == nil {
		return "nil interface"
	}
	return "assigned " + list.Kind()
}

// Get forwards the call's (T, error) as (Object, error).
func Get[T Object](s Source[T]) (Object, error) {
	return s.List()
}

// Failing returns an error beside a zero T, and the slot still receives the conversion.
func Failing[T Object](s Source[T]) string {
	var list Object
	var err error
	list, err = s.List()
	return fmt2(list != nil, err)
}

func fmt2(nonNil bool, err error) string {
	if errors.Is(err, ErrGone) {
		if nonNil {
			return "gone, non-nil interface"
		}
		return "gone, nil interface"
	}
	return "no error"
}

// ErrGone is the error the failing source returns.
var ErrGone = errors.New("gone")
