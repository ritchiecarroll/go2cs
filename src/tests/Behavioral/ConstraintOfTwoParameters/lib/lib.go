// Package lib declares a constraint with a parameter beside the one it constrains.
package lib

type Pairing[T any, K comparable] interface {
	With(K) T
	Get() K
}

// Twice is instantiated by importers.
func Twice[T Pairing[T, K], K comparable](x T, k K) T { return x.With(k).With(k) }

// Log holds the values it is given.
type Log[T Pairing[T, K], K comparable] struct {
	Last T
	Seen map[K]T
}

func (l *Log[T, K]) Add(x T, k K) T {
	if l.Seen == nil {
		l.Seen = map[K]T{}
	}
	l.Last = x.With(k)
	l.Seen[l.Last.Get()] = l.Last
	return l.Last
}
