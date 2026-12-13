package main

import (
	"fmt"

	"DefinedTypeOwnNamePromotedField/donlib"
)

// A defined type over a struct whose embedded struct has a field named like the defined type itself. Go reads the
// field through the defined type (t.Tag); C# cannot give a type a member of its own name, so the converter spells it
// with a marker, and the wrapper must carry a member of that spelling.

// Same package.
type T3 struct{ Tag int }

type S3 struct{ T3 }

type Tag S3

// A type name the converter renames itself (union), so the field's marker doubles.
type T5 struct{ union int }

type S5 struct{ T5 }

type union S5

// A name C# reads as a keyword (file): both the type and the field are renamed.
type T6 struct{ file int }

type S6 struct{ T6 }

type file S6

// Another package's struct.
type N donlib.Outer

// A DIRECT field named like the defined type (depth 0 on the wrapper, not promoted).
type S8 struct{ Lbl int }

type Lbl S8

// A method named like the type shadows the promoted field (depth 0): Go calls the method.
type T7 struct{ Mark int }

type S7 struct{ T7 }

type Mark S7

func (m Mark) Mark() int { return m.T7.Mark * 10 }

func main() {
	var t Tag
	t.Tag = 7
	t.Tag++
	p := &t.Tag
	*p += 100
	fmt.Println("same-package", t.Tag, t.T3.Tag)

	var u union
	u.union = 3
	q := &u.union
	*q *= 2
	fmt.Println("renamed type", u.union, u.T5.union)

	var f file
	f.file = 4
	f.file += 1
	g := &f.file
	*g *= 3
	fmt.Println("keyword", f.file, f.T6.file)

	var n N
	n.N = 9
	r := &n.N
	*r -= 1
	fmt.Println("foreign", n.N, n.Inner.N, n.Own)

	var l Lbl
	l.Lbl = 11
	w := &l.Lbl
	*w += 1
	fmt.Println("direct field", l.Lbl, S8(l).Lbl)

	var m Mark
	m.T7.Mark = 5
	fmt.Println("method shadows", m.Mark(), m.T7.Mark)
}
