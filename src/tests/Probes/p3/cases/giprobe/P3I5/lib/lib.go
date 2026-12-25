// Package lib is the control: the two shapes P3I1 fails on, with no generic interface in them.
package lib

type Object interface{ Name() string }

type Callback[T Object] func(o T) string

func Run[T Object](cb Callback[T], o T) string { return cb(o) }

// Kind names T only in its body.
func Kind[T Object](v any) string {
	if x, ok := v.(T); ok {
		return "T " + x.Name()
	}
	return "other"
}
