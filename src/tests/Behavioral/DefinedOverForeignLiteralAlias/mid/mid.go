package mid

import "DefinedOverForeignLiteralAlias/lib"

type MF lib.F2
type MS lib.S1
type MB lib.S2
type MG lib.G2[string, int]

func (m MF) Call() string { return m("mid") }
func (m *MS) Add(n int)   { m.A += n }
func (m MB) Own() int     { return m.N + m.ID }
func New() MS             { return MS(lib.Make()) }
