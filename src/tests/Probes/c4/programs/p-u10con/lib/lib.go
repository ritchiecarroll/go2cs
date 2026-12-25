package lib

type Agent interface{ ID() string }
type Agg interface{ Count() int }
type Funcs[T Agent] struct{ L []T }

func (f Funcs[T]) Count() int { n := 0; for _, x := range f.L { n += len(x.ID()) }; return n }
