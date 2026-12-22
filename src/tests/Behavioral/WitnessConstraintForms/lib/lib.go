// Package lib declares generic types over constraints written in place.
package lib

type Row[T interface{ Len() int }] struct{ Items []T }

func (r *Row[T]) Total() (n int) {
	for _, item := range r.Items {
		n += item.Len()
	}
	return n
}

type Again[T interface{ Len() int }] struct{ One T }

func (a Again[T]) Len() int { return a.One.Len() }

func Grow[T interface{ Len() int }](xs []T, x T) []T {
	xs[0] = x
	return append(xs, x)
}

type Stringish interface{ String() string }

func Ext[U Stringish](u U) string { return u.String() }
