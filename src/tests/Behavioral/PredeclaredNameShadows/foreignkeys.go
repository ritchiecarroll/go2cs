package main

import (
	"fmt"

	"go2cs/PredeclaredNameShadows/genlib"
)

type fieldRec struct {
	nil int
	genlib.Base
}

type fieldKey struct{ nil int }

type ownRows[T any] genlib.List[T]

// An elided literal inside a generic type of another package: its key is a field where the literal is that of a struct
// among the type arguments, and a use of the variable where it is that of a map or a slice (issue 136).
func foreignKeys(nil int) {
	a := genlib.List[fieldRec]{{nil: nil}, {nil: nil + 1, Base: genlib.Base{N: 5}}}
	b := genlib.List[*fieldRec]{{nil: nil}}
	c := genlib.Dict[string, fieldRec]{"k": {nil: nil}}
	d := genlib.Dict[fieldKey, int]{{nil: nil}: nil}
	e := genlib.List[genlib.List[fieldRec]]{{{nil: nil}}}
	f := genlib.Grid[fieldRec]{{{nil: nil}, {nil: 9}}}
	g := ownRows[fieldRec]{{nil: nil}}
	h := genlib.List[map[int]fieldRec]{{nil: {nil: nil}}}
	i := genlib.Dict[int, fieldRec]{nil: {nil: nil}}
	fmt.Println(a, *b[0], c, d, e, f, g, h, i)
}

// The same text over a map of the other package: its key is the variable named nil, also where a key can be Go's nil.
func foreignMapKeys() {
	var nil any = 5
	a := genlib.AnyBuckets[fieldRec]{{nil: fieldRec{nil: 1}}}
	_, five := a[0][5]
	fmt.Println(len(a[0]), five)

	{
		nil := 4
		b := genlib.Buckets[fieldRec]{{nil: fieldRec{nil: 1}}, {nil: {nil: nil}}}
		c := genlib.Counts[fieldRec]{{nil: nil}}
		fmt.Println(b, c)
	}
}

type nilBase struct{ N int }

func (b *nilBase) Inc() { b.N++ }

type nilHold struct {
	nilBase
	arr [3]int
}

type nilInt struct {
	nil int
	nilBase
	h nilHold
	c <-chan int
}

type nilPtr struct {
	nil *nilBase
	nilBase
}

type nilText struct {
	nil string
	nilHold
}

type nilPromoted struct {
	fieldText
	nilBase
}

type fieldText struct{ nil string }

type nilGeneric[T any] struct {
	nil T
	nilBase
}

type nilNamed nilInt

// An array of a struct with an embed: its elements are built where the field is declared.
type nilArray struct {
	nil int
	h   [1]nilHold
}

type nilArrayBelow struct {
	fieldText
	h [2]nilHold
}

// A field named nil leaves the other fields at their zero values: the embed was built from the field's value.
func nilFields() {
	r := nilInt{nil: 3}
	r.Inc()
	fmt.Println(r.nil, r.nilBase, r.h, r.c == nil, (&nilInt{nil: 4}).nilBase)
	fmt.Println(nilPtr{nil: &nilBase{N: 7}}.nilBase, nilText{nil: "x"}, nilPromoted{fieldText: fieldText{"p"}})
	fmt.Println(nilGeneric[int]{nil: 5}, nilGeneric[string]{nil: "g"}, nilNamed{nil: 6}.nilBase, *new(nilText))
	x, y := nilArray{nil: 8}, nilArrayBelow{fieldText: fieldText{"q"}}
	x.h[0].Inc()
	fmt.Println(x, nilArray{}, y, len(nilArrayBelow{}.h[1].arr))
}
