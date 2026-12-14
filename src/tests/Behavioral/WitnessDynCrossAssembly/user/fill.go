package user

import (
	"fmt"

	"WitnessDynCrossAssembly/decl"
)

// U is user's own type: decl cannot name it, so no pair exists for *U anywhere.
type U struct{ S string }

func (u *U) Set(s string) { u.S = "u:" + s }

// Fill calls decl's idiom generic from another package, over U (no pair: the dynamic witness) and over decl's own L
// (the pair decl places).
func Fill() string {
	return fmt.Sprint(decl.Fill[U]("y", "z"), " ", decl.Fill[decl.L]("w"), " ", decl.Own)
}
