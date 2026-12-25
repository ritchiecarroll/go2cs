package tv

import "m8t/lib"

type wrap struct{ lib.Namer }

type Kept struct{ wrap }

func NewKept(s string) Kept { return Kept{wrap{lib.N{S: s}}} }
