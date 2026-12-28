package lib2

import "WitnessEveryParameter/funcs/lib"

type G func() int

func (g G) Do() int { return g() + 100 }

func Pool(n int) lib.Pool[G]        { return lib.Put(G(func() int { return n })) }
func Mux(u lib.Up) *lib.Mux[lib.Up] { return lib.NewMux(u) }
