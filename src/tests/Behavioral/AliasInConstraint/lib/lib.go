// Package lib has the same shapes in a library, and an alias for its importers.
package lib

type Shower = interface{ Show() string }

type Shown interface{ Shower }

func Shows[S Shower](xs []S) (r string) {
	for _, x := range xs {
		r += x.Show()
	}
	return
}

func Showns[S Shown](xs []S) string { return Shows(xs) }

type own string

func (o own) Show() string { return "own " + string(o) }

// Own hands a type of the library's own on.
func Own() string { return Showns([]own{"a", "b"}) }
