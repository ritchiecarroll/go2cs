package lib

type Shower interface{ Show() string }
type Namer interface{ Name() string }
type Bumper interface{ Bump() }

type Box[T any] struct{ V T }

type Flags uint64
