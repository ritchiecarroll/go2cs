package bind

import "fmt"

type Speaker1 interface{ Speak() string }

type hold struct{ f func() string }

func ignore(f func() string) {}
func maybe(f func() string, call bool) {
	if call {
		f()
	}
}
func give(s Speaker1) func() string       { return s.Speak }
func two(s Speaker1) (func() string, int) { return s.Speak, 1 }
func isNil(f func() string) bool          { return f == nil }
func vari(fs ...func() string) int        { return len(fs) }

// RunUses puts them where the value is kept or dropped.
func RunUses() {
	var s Speaker1
	try("argument ignored", func() { ignore(s.Speak) })
	try("argument maybe", func() { maybe(s.Speak, false) })
	try("returned unused", func() { give(s) })
	try("returned blank", func() { _ = give(s) })
	try("two results", func() { _, n := two(s); _ = n })
	try("compared", func() { fmt.Print(isNil(s.Speak)) })
	try("variadic", func() { vari(s.Speak) })
	try("struct", func() { h := hold{s.Speak}; _ = h })
	try("struct pointer", func() { h := &hold{s.Speak}; _ = h })
	try("field", func() { var h hold; h.f = s.Speak; _ = h })
	try("slice", func() { h := []func() string{s.Speak}; _ = h })
	try("slice element", func() { h := make([]func() string, 1); h[0] = s.Speak })
	try("map", func() { h := map[int]func() string{1: s.Speak}; _ = h })
	try("any", func() { h := any(s.Speak); _ = h })
	try("closure", func() { f := s.Speak; h := func() { f() }; _ = h })
	try("array", func() { h := [1]func() string{s.Speak}; _ = h })
	try("live later", func() {
		f := s.Speak
		if len(fmt.Sprint(1)) > 5 {
			f()
		}
	})
	try("reassigned", func() { f := s.Speak; f = func() string { return "" }; f() })
	try("branches", func() {
		var f func() string
		if len(fmt.Sprint(1)) == 1 {
			f = s.Speak
		}
		f = func() string { return "x" }
		fmt.Print(f())
	})
	try("compare", func() { fmt.Print(s.Speak == nil) })
	try("conversion", func() { type fn func() string; f := fn(s.Speak); _ = f })
	try("channel", func() { c := make(chan func() string, 1); c <- s.Speak })
	try("parens", func() { f := (s.Speak); _ = f })
	for range 3 {
		func() {
			defer func() { recover() }()
			ignore(s.Speak)
		}()
	}
}
