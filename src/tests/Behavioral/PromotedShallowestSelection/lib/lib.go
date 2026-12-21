// Package lib holds the exported types a consumer embeds beside its own: each reaches Decode or Name at a depth Go
// ranks against the consumer's embeds.
package lib

type Decoder interface{ Decode() string }

// Direct declares Decode: one level below a struct that embeds it.
type Direct struct{}

func (Direct) Decode() string { return "Direct.Decode" }

// Wrap promotes Direct's Decode: two levels below a struct that embeds it.
type Wrap struct{ Direct }

type decoderI interface{ Decode() string }

type dec struct{ s string }

func (d dec) Decode() string { return "decoded " + d.s }

// Gen promotes Decode through an unexported interface embed.
type Gen[T any] struct{ decoderI }

func NewGen[T any](s string) Gen[T] { return Gen[T]{dec{s}} }

// Box declares Name and, on its pointer, Bump.
type Box struct {
	V int
	N int
}

func (b Box) Name() string { return "lib.Box" }

func (b *Box) Bump() { b.N++ }

// EInner holds the field Elem; EDeep holds it two levels below a struct that embeds it.
type EInner struct{ Elem int }

type EDeep struct{ EInner }

// ET declares Elem; EWrap holds it two levels below a struct that embeds it.
type ET struct{}

func (ET) Elem() string { return "lib.ET.Elem" }

type EWrap struct{ ET }

// vhidden is unexported: its fields promote through VHold one level down and through VHold2 two levels down.
// Elem is exported, so it ranks against another package's method Elem; elem is this package's own name.
type vhidden struct {
	Elem int
	elem int
}

type VHold struct{ vhidden }

type vdeeper struct{ vhidden }

type VHold2 struct{ vdeeper }
