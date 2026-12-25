package lib

import "fmt"

type Namer interface{ Name() string }

type Getter[T any] interface{ Get() T }

type ViaIface[T any] struct {
	Namer
	V T
}

type ViaGen[T any] struct {
	Getter[T]
	N int
}

type ViaStringer[T any] struct {
	fmt.Stringer
	V T
}
