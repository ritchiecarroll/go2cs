// Embedded interfaces whose Go names are C# keywords. The field an embed declares has the name of its type, so every
// member the generator forwards to it names the field with C#'s `@` (`m_box.Value.@this.Pull()`): in the pointer and value
// adapters, in the promotion of a whole interface, through a struct embed, an alias and a generic struct.
package main

import "fmt"

type this interface{ Pull() string }
type fixed interface{ Push(s string) string }
type both interface {
	Pull() string
	Push(s string) string
	Status() string
}

type port struct{ n int }

func (p port) Pull() string         { return fmt.Sprint("pull ", p.n) }
func (p port) Push(s string) string { return fmt.Sprint("push ", s, p.n) }

// Two embedded interfaces; the value adapter and the pointer adapter.
type params struct {
	this
	fixed
}

func (p params) Status() string { return "params" }

type sealed struct {
	this
	fixed
	calls int
}

func (s *sealed) Status() string { s.calls++; return fmt.Sprint("sealed ", s.calls) }

// One embedded interface, promoted whole.
type only struct{ this }

// The name of one of Go's own types, which C# has as a keyword too.
type bool interface{ Shut() string }
type door struct {
	bool
	n int
}
type void struct{ bool }

func (port) Shut() string { return "shut" }

// The interface below a struct embed, by value and by pointer.
type base struct {
	this
	kind int
}
type event struct {
	base
	fixed
}

func (e *event) Status() string { return fmt.Sprint("event ", e.kind) }

type lock struct {
	*base
	fixed
}

func (l lock) Status() string { return fmt.Sprint("lock ", l.kind) }

// An alias names the field.
type ref = this
type char struct {
	ref
	fixed
}

func (char) Status() string { return "char" }

// A generic interface in a generic struct.
type is[T any] interface{ Get() T }
type object[T any] struct {
	is[T]
	this
}
type getter[T any] interface {
	Get() T
	Pull() string
}
type seven struct{}

func (seven) Get() int { return 7 }

func pulled[P this](p P) string { return p.Pull() }

func keywordEmbeds() {
	p := port{3}

	for _, b := range []both{
		params{p, p}, &params{p, p}, &sealed{p, p, 1}, &event{base{p, 9}, p},
		lock{&base{p, 8}, p}, &lock{&base{p, 7}, p}, char{p, p}, &char{p, p},
	} {
		fmt.Println(b.Pull(), b.Push("a"), b.Status())
	}

	for _, t := range []this{only{p}, &only{p}, base{p, 1}, &base{p, 1}, &event{base{p, 9}, p}} {
		fmt.Println(t.Pull())
	}

	for _, g := range []getter[int]{object[int]{seven{}, p}, &object[int]{seven{}, p}} {
		fmt.Println(g.Get(), g.Pull())
	}

	for _, b := range []bool{door{p, 1}, &door{p, 2}, void{p}, &void{p}} {
		fmt.Println(b.Shut())
	}

	fmt.Println(pulled(only{p}), pulled(&only{p}), pulled(&event{base{p, 9}, p}))

	defer func() { fmt.Println("nil field:", recover() != nil) }()

	var t this = &only{}
	t.Pull()
}
