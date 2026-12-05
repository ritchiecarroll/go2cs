// Package mnrlib declares a constant named Main, as golang.org/x/net/html/atom does, beside a field and a method of that
// name whose spellings are the controls.
package mnrlib

type Atom uint32

const (
	Main Atom = 1
	Body Atom = 2
)

// Lookup reads Main inside its own package.
var Lookup = map[string]Atom{"main": Main, "body": Body}

type T struct{ Main int }

type U struct{}

func (U) Main() int { return 11 }
