// A constraint embeds an alias of an interface that has no name of its own, and its type parameter is handed to a function under
// the alias. All forms here take values only: a pointer would select a shape witness for each of the functions.
package main

import (
	"fmt"

	"AliasInConstraint/lib"
)

type Shower = interface{ Show() string }

// Same is a second alias of an equal interface, Again an alias of an alias.
type Same = interface{ Show() string }
type Again = Shower

type Shown interface{ Shower }
type Both interface {
	Shower
	fmt.Stringer
}
type Deep interface{ Both }
type Other interface{ Same }
type Third interface{ Again }
type Foreign interface{ lib.Shower }
type Extra interface {
	Shower
	Extra() int
}

// Own has the method and does not embed the alias.
type Own interface {
	~int
	Show() string
}

func Shows[S Shower](xs []S) (r string) {
	for _, x := range xs {
		r += x.Show()
	}
	return
}

func Showns[S Shown](xs []S) string     { return Shows(xs) }
func Boths[S Both](xs []S) string       { return Shows(xs) + xs[0].String() }
func Deeps[S Deep](xs []S) string       { return Shows(xs) + Boths(xs) }
func Others[S Other](xs []S) string     { return Shows(xs) }
func Thirds[S Third](xs []S) string     { return Shows(xs) }
func Foreigns[S Foreign](xs []S) string { return Shows(xs) }
func Extras[S Extra](xs []S) string     { return Shows(xs) + fmt.Sprint(xs[0].Extra()) }
func Owns[S Own](xs []S) string         { return Shows(xs) + fmt.Sprint(int(xs[0])+1) }
func Inlines[S interface {
	Shower
	String() string
}](xs []S) string {
	return Shows(xs) + xs[1].String()
}

type card int

func (c card) Show() string   { return fmt.Sprintf("<%d>", int(c)) }
func (c card) String() string { return "card" }
func (c card) Extra() int     { return 7 }

func main() {
	c := []card{1, 2}
	fmt.Println(Showns(c), Boths(c), Deeps(c), Others(c), Thirds(c))
	fmt.Println(Foreigns(c), Extras(c), Owns(c), Inlines(c), lib.Own())
}
