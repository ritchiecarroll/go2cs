package main

import "fmt"

type namer interface{ Name() string }

type impl struct{ n string }

func (i impl) Name() string { return i.n }

// S promotes Name from an embedded interface.
type S struct{ namer }

// D promotes Name through a struct embed, two levels down.
type wrap struct{ namer }
type D struct{ wrap }

// P embeds a pointer to a struct that embeds the interface.
type P struct{ *wrap }

func main() {
	s := S{impl{"s"}}
	byValue := S.Name     // func(S) string
	byPointer := (*S).Name // func(*S) string
	fmt.Println(byValue(s), byPointer(&s))

	s2 := s
	s.namer = impl{"changed"}
	fmt.Println(byValue(s2), byValue(s), byPointer(&s))

	d := D{wrap{impl{"d"}}}
	fmt.Println(D.Name(d), (*D).Name(&d))

	p := P{&wrap{impl{"p"}}}
	fmt.Println(P.Name(p), (*P).Name(&p))

	// The interface's own method expression, for contrast.
	fmt.Println(namer.Name(impl{"i"}))

	var nilS S
	func() {
		defer func() { fmt.Println("recovered:", recover() != nil) }()
		fmt.Println(S.Name(nilS))
	}()
}
