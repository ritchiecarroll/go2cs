package lib2

import "ForeignDefinedEmbedNames/lib"

type D lib.Base
type E lib.MD

type F struct{ lib.MD }
type G F

func NewE(n int) E { return E(lib.NewMD(n)) }
