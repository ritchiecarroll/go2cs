package lib

import "context"

type SX struct{ X int }
type IF interface{ F() int }

// The same method sets as package main's, written here.
type AnonStruct interface{ M(SX) }
type AnonIface interface{ M(IF) error }
type AnonFunc interface {
	M(func(SX, ...IF) error) map[string]*SX
}
type Ptr interface{ M(*SX) }
type Var interface{ M(...IF) }
type Ctx interface {
	Do(context.Context, any) (any, error)
}
type Box[T any] struct{ V T }
type Gen[T any] interface{ Get(Box[T]) []T }
type Both interface {
	AnonStruct
	Name() string
}
type H struct {
	A  AnonStruct
	I  AnonIface
	F  AnonFunc
	P  Ptr
	V  Var
	C  Ctx
	G  Gen[SX]
	B  Both
	An interface{ M(SX) }
	Al Alias
	E  error
	Er interface{ error }
}
type Alias = interface{ M(SX) }
