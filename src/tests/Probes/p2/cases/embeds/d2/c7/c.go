// Package c7: the deep field is an exported alias of an unexported interface.
package c7

import "example.com/probe/libs"

type S struct{ libs.Shows }

type T struct{ libs.Shows }

func (T) Loud() string { return "own loud" }

func Run() string {
	s := S{libs.NewShows()}
	t := T{libs.NewShows()}
	return s.Shows.Loud() + t.Loud()
}
