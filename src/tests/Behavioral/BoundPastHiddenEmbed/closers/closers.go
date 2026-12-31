// Package closers: the methods of a hidden interface.
package closers

import (
	"fmt"

	"BoundPastHiddenEmbed/closers/lib"
)

type o struct{ lib.H }
type op struct{ *lib.PH }

func run() {
	h, ph, d, s := lib.NewH("h1"), lib.NewPH("p1"), lib.NewD("d1"), lib.NewSay("s1")
	x, y := o{h}, op{&ph}
	defer h.Close()
	defer ph.Close()
	defer d.Close()
	defer s.Close()
	defer s.Say("1")
	defer x.Say("2")
	defer y.Say("3")
	defer d.Say("4")
	f1, f2, f3, f4, f5, f6 := h.Say, ph.Say, d.Say, s.Say, x.Say, y.Say
	h.Set("h2")
	ph.Set("p2")
	d.Set("d2")
	s.Set("s2")
	x.Set("x2")
	for _, f := range []func(string) string{f1, f2, f3, f4, f5, f6, h.Say, ph.Say, d.Say, s.Say, x.Say, y.Say} {
		fmt.Println(f("!"))
	}
	fmt.Println(s.Say("a"), (*s).Say("b"))
	done := make(chan bool)
	go func() { defer close(done); defer s.Close() }()
	<-done
}

func param(s *lib.Say, h lib.Say, d *lib.D) {
	defer s.Say("p")
	defer h.Say("q")
	defer d.Say("r")
	f, g := s.Say, h.Say
	fmt.Println(f("1"), g("2"), s.Say("3"), h.Say("4"))
}

func try(n string, f func()) {
	defer func() { fmt.Println(n, recover()) }()
	f()
	fmt.Println(n, "after")
}

// Run runs it.
func Run() {
	run()
	s := lib.NewSay("P")
	param(s, *s, lib.NewD("Q"))
	try("a", func() { var h lib.H; defer h.Close(); fmt.Println("in") })
	try("b", func() { var h lib.PH; defer h.Close(); fmt.Println("in") })
	try("c", func() { var h lib.Say; defer h.Close(); fmt.Println("in") })
	try("d", func() { var h *lib.Say; defer h.Say("x"); fmt.Println("in") })
	try("e", func() { var h o; defer h.Close(); fmt.Println("in") })
	try("f", func() { h := op{&lib.PH{}}; defer h.Close(); fmt.Println("in") })
	try("g", func() { var h lib.Say; f := h.Say; fmt.Println("in", f != nil) })
	try("h", func() { var h op; f := h.Say; fmt.Println("in", f != nil) })
}
