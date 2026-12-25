package main

import (
	"fmt"

	"P3RA/lib/rlib"
	"P3RA/lib/rlib2"
	"P3RA/lib/rmid"
)

type byValue struct{ rlib.V }
type deep struct{ byValue }

// Two embeds of other packages, the method at different depths.
type hv struct {
	rlib.Holder
	rlib.V
}
type vh struct {
	rlib.V
	rlib.Holder
}
type wv struct {
	rlib.W
	rlib.V
}
type hw struct {
	rlib.Holder
	rlib.W
}
type wm struct {
	rlib.W
	rmid.Mid
}
type hm struct {
	rlib.Holder
	rmid.Mid
}
type md struct {
	rmid.Mid
	deep
}
type ghv[T any] struct {
	rlib.Holder
	rlib.V
	t T
}
type hvAgain hv
type hmAgain hm
type inHv struct{ hv }
type inPtrHv struct{ *hv }

// Two packages' seal in one struct.
type two struct {
	rlib.V
	rlib2.W
}
type twoDeep struct {
	rlib.Holder
	rlib2.W
}
type three struct {
	rlib.V
	rlib2.W
}

func (three) seal() string { return "main seal" }

type overBoth struct{ rlib.Both }
type twoAgain two
type gtwo[T any] struct {
	rlib.V
	rlib2.W
	t T
}

// A field, or an interface's method, of the name.
type hasField struct{ Decode string }
type fwrap struct{ hasField }
type fieldBelow struct {
	fwrap
	rlib.V
}
type fieldAbove struct {
	hasField
	byValue
}
type holder struct{ rlib.Decoder }
type ifaceBelow struct {
	holder
	rlib.V
}
type ifaceAbove struct {
	rlib.Decoder
	deep
}
type ifaceTie struct {
	rlib.Decoder
	rlib.V
}
type ifaceAgain ifaceAbove
type ownPtr struct{ rlib.V }

func (*ownPtr) Decode() string { return "own pointer decode" }

type box[T any] struct {
	rlib.V
	value T
}
type holdsBox struct{ box[int] }
type holdsPtrBox struct{ *box[string] }
type boxInt box[int]
type boxAlias = box[bool]
type gptr[T any] struct {
	*rlib.Counter
	v T
}

type text struct{}

func (text) Decode() string { return "text decode" }

func show(name string, value any) {
	here := "no"
	if s, ok := value.(rlib.Sealed); ok {
		here = s.Decode()
	}
	kind := "?"
	switch value.(type) {
	case rlib.Marker, rlib.Other:
		kind = "marker/other"
	case text, *text:
		kind = "text"
	case rlib2.Sealed2:
		kind = "sealed2"
	case rlib.Sealed:
		kind = "sealed"
	case rlib.Decoder:
		kind = "decoder"
	default:
		kind = "none"
	}
	fmt.Printf("%s: %s | %s | %s | %s | %t | %s | %s\n", name, rlib.IsSealed(value), rlib.Kind(value), rlib.IsSealer(value), rlib2.IsSealed2(value), rmid.IsSealed(value), here, kind)
}

func main() {
	v := rlib.V{Name: "v"}
	low := rlib.NewHolder("low")
	w := rlib.W{V: rlib.V{Name: "w"}}
	m := rmid.Mid{V: rlib.V{Name: "m"}}
	d := deep{byValue{rlib.V{Name: "d"}}}

	show("hv", hv{low, v})
	show("*hv", &hv{low, v})
	show("vh", vh{v, low})
	show("*vh", &vh{v, low})
	show("wv", wv{w, v})
	show("*wv", &wv{w, v})
	show("hw", hw{low, w})
	show("*hw", &hw{low, w})
	show("wm", wm{w, m})
	show("*wm", &wm{w, m})
	show("hm", hm{low, m})
	show("*hm", &hm{low, m})
	show("md", md{m, d})
	show("*md", &md{m, d})
	show("ghv", ghv[int]{low, v, 1})
	show("*ghv", &ghv[string]{low, v, "s"})
	show("hvAgain", hvAgain{low, v})
	show("*hvAgain", &hvAgain{low, v})
	show("hmAgain", hmAgain{low, m})
	show("inHv", inHv{hv{low, v}})
	show("inPtrHv", inPtrHv{&hv{low, v}})
	show("*inPtrHv", &inPtrHv{&hv{low, v}})

	show("two", two{V: v})
	show("*two", &two{V: v})
	show("twoDeep", twoDeep{Holder: low})
	show("*twoDeep", &twoDeep{Holder: low})
	show("three", three{V: v})
	show("*three", &three{V: v})
	fmt.Println(three{}.seal())
	show("Both", rlib.Both{})
	show("*Both", &rlib.Both{})
	show("overBoth", overBoth{})
	show("*overBoth", &overBoth{})
	show("twoAgain", twoAgain{V: v})
	show("gtwo", gtwo[int]{V: v})
	show("*gtwo", &gtwo[int]{V: v})
	show("rlib2.W", rlib2.W{})
	fmt.Println(rlib.BothSeal())

	show("fieldBelow", fieldBelow{V: v})
	show("*fieldBelow", &fieldBelow{V: v})
	show("fieldAbove", fieldAbove{byValue: byValue{v}})
	show("ifaceBelow", ifaceBelow{holder{text{}}, v})
	show("*ifaceBelow", &ifaceBelow{holder{text{}}, v})
	show("ifaceAbove", ifaceAbove{text{}, d})
	show("*ifaceAbove", &ifaceAbove{text{}, d})
	show("ifaceTie", ifaceTie{text{}, v})
	show("*ifaceTie", &ifaceTie{text{}, v})
	show("ifaceAgain", ifaceAgain{text{}, d})
	show("*ifaceAgain", &ifaceAgain{text{}, d})
	show("ownPtr", ownPtr{v})
	show("*ownPtr", &ownPtr{v})
	show("holdsBox", holdsBox{box[int]{V: v}})
	show("*holdsBox", &holdsBox{box[int]{V: v}})
	show("holdsPtrBox", holdsPtrBox{&box[string]{V: v}})
	show("boxInt", boxInt{V: v})
	show("*boxInt", &boxInt{V: v})
	show("boxAlias", boxAlias{V: v})
	show("*boxAlias", &boxAlias{V: v})
	c := &rlib.Counter{}
	show("gptr", gptr[int]{c, 1})
	show("*gptr", &gptr[string]{c, "s"})
	fmt.Println(c.Count)
	show("text", text{})
	show("nil", nil)
	var typedNil *hv
	fmt.Println(rmid.IsSealed(typedNil), rlib2.IsSealed2(typedNil) == "no")
}
