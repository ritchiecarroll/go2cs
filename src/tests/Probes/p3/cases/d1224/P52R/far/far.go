// Package far holds lib's structs, and has no method of its own.
package far

import "P52R/lib"

type Far struct{ *lib.Holds }

type FarValue struct{ lib.Holds }

type FarNamed struct{ *lib.Named }

type Farther struct{ *Far }

type FarDefined Far
