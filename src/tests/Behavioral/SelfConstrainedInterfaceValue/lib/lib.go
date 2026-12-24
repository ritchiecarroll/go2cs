// Package lib declares interfaces that constrain their own type parameter.
package lib

type Keyed[T Keyed[T]] interface {
	Double() T
	Key() string
}

// Pairing has a second parameter beside the one it constrains by itself.
type Pairing[T Pairing[T, K], K any] interface {
	With(K) T
	Get() K
}

func Twice[T Keyed[T]](x T) T { return x.Double().Double() }

func Last[T Keyed[T]](ks ...Keyed[T]) T { return ks[len(ks)-1].Double() }
