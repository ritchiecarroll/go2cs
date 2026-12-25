// Package lib has structs that reach lib2's method through an unexported struct of its own, or without one.
package lib

import "rm1/lib2"

type hidGen struct{ lib2.Over }

type hidPlain struct{ lib2.Plain }

type Y1 struct{ *hidGen }         // pointer to an unexported struct, the generic two levels below
type Y2 struct{ hidGen }          // the same by value
type Y3 struct{ *hidPlain }       // pointer to an unexported struct over a plain struct
type Y4 struct{ lib2.Over }       // no unexported struct on the way
type Y5 struct{ *lib2.G[string] } // the generic struct itself
type Y6 struct{ hidPlain }        // an unexported struct over a plain struct, by value
