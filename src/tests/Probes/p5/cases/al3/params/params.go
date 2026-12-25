package params

type Opt = struct{ Name string }
type Opts = []Opt

type Box[T any] struct{ V T }
type BoxInt = Box[int]
