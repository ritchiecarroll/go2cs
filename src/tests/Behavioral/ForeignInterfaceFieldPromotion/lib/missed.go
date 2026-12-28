package lib

import "strconv"

// The interfaces that the structs below embed, one of them unexported, and the exported ones that ask for the same methods.
type decoder interface{ Decode() string }
type Decoder interface{ Decode() string }
type Writer interface{ Write() string }

// Hidden has Decode from an interface that no other package can name, and Outer and ToHidden one level further down.
type Hidden struct{ decoder }
type Outer struct{ Hidden }
type ToHidden struct{ *Hidden }

func NewHidden(d Decoder) Hidden { return Hidden{d} }

// Text has String from an unexported interface: fmt asks for it.
type Text struct{ stringer }
type stringer interface{ String() string }

func NewText(s stringer) Text { return Text{s} }

// Far has Decode three levels below itself, from an interface.
type Near struct{ Decoder }
type Far struct{ Near }

// V declares Decode.
type V struct{ N int }

func (v V) Decode() string { return "V's " + strconv.Itoa(v.N) }

// Counter's Write has a pointer receiver. ByPointer has it in its value method set, ByValue does not.
type Counter struct{ n int }

func (c *Counter) Write() string { c.n++; return "written " + strconv.Itoa(c.n) }

type ByPointer struct{ *Counter }
type ByPointer2 struct{ ByPointer }
type ByValue struct{ Counter }
