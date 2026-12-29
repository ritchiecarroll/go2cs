package main

import (
	"fmt"

	"go/dtpmlib"
)

// A struct that embeds a defined type over the other package's struct: the promoted method is an entry of the defined type, not
// of the struct around it, so a method expression of that struct walks to it (J559).

type LocalPanel dtpmlib.Panel

type LocalPointer dtpmlib.PanelPointer

type LocalHidden dtpmlib.HiddenPanel

type LocalCell dtpmlib.CellPanel

type LocalGeneric dtpmlib.GenericPanel[int]

type LocalTwice LocalPanel

type LocalAlias = LocalPanel

type desk struct{ LocalPanel }

type deskPointer struct{ *LocalPanel }

type deskOfPointer struct{ LocalPointer }

type deskHidden struct{ LocalHidden }

type deskCell struct{ LocalCell }

type deskGeneric[T any] struct {
	LocalGeneric
	Extra T
}

type deskTwice struct{ LocalTwice }

type deskAlias struct{ LocalAlias }

type room struct{ *desk }

func embeddedExpressions() {
	d := desk{LocalPanel{dtpmlib.Dial{Turns: 2}}}
	read, readPointer, turn := desk.Read, (*desk).Read, (*desk).Turn
	fmt.Println("embedded:", read(d, 10), readPointer(&d, 10), turn(&d, 3), d.Turns, read(d, 10))

	p := deskPointer{&LocalPanel{dtpmlib.Dial{Turns: 4}}}
	fmt.Println(deskPointer.Read(p, 10), (*deskPointer).Read(&p, 10), deskPointer.Turn(p, 1), p.Turns)

	q := deskOfPointer{LocalPointer{&dtpmlib.Dial{Turns: 6}}}
	fmt.Println(deskOfPointer.Read(q, 10), (*deskOfPointer).Read(&q, 10), deskOfPointer.Turn(q, 1), q.Turns)

	var h deskHidden
	(*deskHidden).Bump(&h, "hidden")
	fmt.Println(deskHidden.Count(h), (*deskHidden).Count(&h))

	var c deskCell
	(*deskCell).Hold(&c, "cell")
	fmt.Println(deskCell.Held(c), (*deskCell).Held(&c))

	var g deskGeneric[string]
	(*deskGeneric[string]).Hold(&g, 7)
	fmt.Println(deskGeneric[string].Held(g), (*deskGeneric[string]).Held(&g))

	t, a, r := deskTwice{LocalTwice(d.LocalPanel)}, deskAlias{d.LocalPanel}, room{&d}
	fmt.Println(deskTwice.Read(t, 1), (*deskTwice).Read(&t, 1), deskAlias.Read(a, 1), room.Read(r, 1), (*room).Read(&r, 1), room.Turn(r, 1), d.Turns)

	// A nil pointer panics in the wrapper, and a value is read when the expression is called.
	func() {
		defer func() { fmt.Println("nil:", recover() != nil) }()
		readPointer(nil, 1)
	}()
	for _, f := range []func(desk, int) int{desk.Read, func(d desk, n int) int { return -n }} {
		fmt.Print(f(d, 2), " ")
	}
	fmt.Println()
}
