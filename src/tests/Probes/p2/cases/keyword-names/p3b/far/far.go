package far

import "example.com/probe/lib"

type Far struct{ *lib.Holds }
type FarValue struct{ lib.Holds }
type FarNamed struct{ *lib.Named }
type Farther struct{ *Far }
type FarDefined Far
