package main

import (
	"fmt"

	"SealedInterfaceThroughEmbed/lib"
)

// Sealed embeds lib's interface and has its name, so in the structs over it that name is a struct, and hides the interface.
// They have seal all the same.
type Sealed struct{ lib.Sealed }
type Doc struct{ Sealed }
type PointerDoc struct{ *Sealed }
type DeepDoc struct{ Doc }

// A field of the struct's own hides it here, on the way through this package's struct and through lib's.
type holder struct{ lib.Sealed }
type hiddenByField struct {
	holder
	Sealed string
}
type throughBox struct {
	*lib.Box
	Sealed string
}
type throughHiddenBox struct {
	lib.HiddenBox
	Sealed string
}

// This package's seal beside lib's.
type ownSeal struct {
	holder
	Sealed string
}

func (ownSeal) seal() string { return "own seal" }

// Decode is the struct's own, and seal is lib's.
type ownDecode struct{ Sealed }

func (ownDecode) Decode() string { return "own decode" }

type docBox[T any] struct {
	Sealed
	value T
}

// lib's seal comes with an interface that embeds lib.Sealed: lib's, and this package's.
type Step struct{ lib.Step }
type stepDoc struct{ Step }
type mineBox struct{ Mine }
type mineDoc struct {
	mineBox
	Mine int
}

// One of the interface's unexported methods from a struct of lib's, and the other from lib's interface.
type besideMarker struct {
	lib.M
	lib.Sealed
}
type besideCounted struct {
	*lib.Counted
	holder
}
type besideBox[T any] struct {
	lib.Counted
	holder
	value T
}

// The struct's own mark hides neither of lib's.
type ownMark struct{ lib.Marked }

func (ownMark) mark() { fmt.Println("own mark") }

// A generic interface of lib's: beside an own method of the struct, and below a field of its name.
type ownKept[E any] struct{ lib.Keeps[E] }

func (ownKept[E]) Kept() (kept E) { return }

type keepsBelow[E any] struct {
	keepsHolder[E]
	Keeps int
}
type keepsHolder[E any] struct{ lib.Keeps[E] }

// Two of the interface, equally deep: neither is promoted.
type both struct {
	Sealed
	holder
}

func use[S lib.Sealed](s S) string { return lib.IsSealed(s) }

func behindField(v lib.V) {
	s := Sealed{v}
	doc := Doc{s}

	show("Doc", doc)
	show("*Doc", &doc)
	show("PointerDoc", PointerDoc{&s})
	show("*PointerDoc", &PointerDoc{&s})
	show("DeepDoc", DeepDoc{doc})
	show("*DeepDoc", &DeepDoc{doc})
	show("hiddenByField", hiddenByField{holder{v}, "f"})
	show("*hiddenByField", &hiddenByField{holder{v}, "f"})
	show("throughBox", throughBox{&lib.Box{Sealed: v}, "f"})
	show("throughHiddenBox", throughHiddenBox{lib.NewHiddenBox(v), "f"})
	show("ownSeal", ownSeal{holder{v}, "f"})
	fmt.Println(ownSeal{}.seal())
	show("ownDecode", ownDecode{s})
	show("docBox", docBox[int]{s, 1})
	show("*docBox", &docBox[string]{s, "s"})
	show("stepDoc", stepDoc{Step{lib.Stepper{V: v}}})
	fmt.Println(lib.Steps(stepDoc{Step{lib.Stepper{V: v}}}), lib.Steps(doc))
	show("mineDoc", mineDoc{mineBox{&extra{v}}, 1})
	show("both", both{s, holder{v}})

	type local struct{ Sealed }
	show("local doc", local{s})
	show("literal", struct {
		holder
		Sealed int
	}{holder{v}, 1})

	show("besideMarker", besideMarker{Sealed: v})
	show("*besideMarker", &besideMarker{Sealed: v})
	fmt.Println(lib.IsMarked(besideMarker{Sealed: v}), lib.IsMarked(&besideMarker{Sealed: v}), lib.IsMarked(doc))

	counted := &lib.Counted{}
	box := besideBox[int]{holder: holder{v}}
	show("besideCounted", besideCounted{counted, holder{v}})
	fmt.Println(lib.IsMarked(besideCounted{counted, holder{v}}), lib.IsMarked(&besideCounted{counted, holder{v}}), counted.Marks)
	fmt.Println(lib.IsMarked(box), lib.IsMarked(&box), box.Marks)

	marked := lib.Both{V: v, Counted: counted}
	ownMark{marked}.mark()
	fmt.Println(lib.IsMarked(ownMark{marked}), lib.IsMarked(&ownMark{marked}), counted.Marks)

	keeper := lib.NewKeeper(3)
	fmt.Println(lib.Keep(ownKept[int]{keeper}, 4), lib.Keep(&ownKept[int]{keeper}, 5), lib.Keep(ownKept[int]{keeper}, "s"))
	fmt.Println(lib.Keep(keepsBelow[int]{keepsHolder[int]{keeper}, 1}, 4), lib.Keep(&keepsBelow[int]{keepsHolder[int]{keeper}, 1}, 5))

	fmt.Println(use(doc), use(&doc), use(PointerDoc{&s}), use(docBox[int]{s, 1}))

	besideHidden(v)
}
