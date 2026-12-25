package lib

type ID[T any] int

func (id ID[T]) Next() ID[T] { return id + 1 }

type UID[T any] ID[T]

type Plain int

type F[T any] float64

type S[T any] string

type L[T any] []T

type St[T any] struct{ V T }
