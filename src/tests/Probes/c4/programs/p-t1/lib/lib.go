package lib

type Decoder interface{ Decode() string }

type A struct{ s string }

func (A) Decode() string { return "A" }

type b struct{ s string }

func (b) Decode() string { return "b" }

type B2 struct{ s string }

func (*B2) Decode() string { return "B2" }

// Tie has no Decode: A and b tie.
type Tie struct {
	A
	b
}

// Tie2 has none: a value and a pointer method.
type Tie2 struct {
	A
	*B2
}

// Both unexported.
type c struct{ s string }

func (*c) Decode() string { return "c" }

type Tie3 struct {
	b
	c
}

type deep struct{ Tie3 }

// Tie4 has the tie two down.
type Tie4 struct{ deep }

type decI interface{ Decode() string }

// TieI ties an interface with a struct.
type TieI struct {
	decI
	b
}

type fld struct{ Decode int }

// TieF ties a field with a method.
type TieF struct {
	fld
	b
}

// Hid has Decode from a hidden interface, one down.
type Hid struct{ decI }

func NewHid() Hid { return Hid{A{}} }

type One struct{ s string }

func (One) Decode() string { return "One" }

type String struct{ s string }

func (String) String() string { return "S1" }

type string2 struct{ s string }

func (string2) String() string { return "S2" }

type TieS struct {
	String
	string2
}
type StrOne struct{ s string }

func (StrOne) String() string { return "StrOne" }

// DTie is defined over a struct that ties; Own ties and declares its own.
type DTie Tie

type Own struct {
	A
	b
}

func (Own) Decode() string { return "Own" }

type I1 interface{ Decode() string }
type I2 interface{ Decode() string }

// II ties two interfaces; IIOwn declares its own.
type II struct {
	I1
	I2
}
type IIOwn struct {
	I1
	I2
}

func (IIOwn) Decode() string { return "IIOwn" }

// GTie ties, and is generic.
type GTie[T any] struct {
	A
	b
	V T
}

// Far has Decode three down.
type f1 struct{ A }
type f2 struct{ f1 }
type Far struct{ f2 }
