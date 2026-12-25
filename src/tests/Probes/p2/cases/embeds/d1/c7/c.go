// Package c7: the deep field is an exported alias of an unexported interface.
package c7

import "example.com/probe/libs"

type S struct{ libs.Shows }

type T struct{ libs.Shows }

func (T) Loud() string { return "own loud" }

func Run() string {
	s := S{libs.NewShows()}
	t := T{libs.NewShows()}
	var o libs.Shown = s
	var q libs.Shown = t
	return o.Loud() + o.Soft() + q.Loud() + q.Soft() + t.Soft()
}
