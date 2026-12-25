// Package lib holds exported structs whose promoted methods come from fields this package does not export.
package lib

type decoderI interface{ Decode() string }

type dec struct{ s string }

func (d dec) Decode() string { return "decoded " + d.s }

type holder struct{ decoderI }

func (h holder) N() int { return len(h.Decode()) }

// Bump is a pointer-receiver method of the hidden struct.
func (h *holder) Bump() int {
	h.decoderI = dec{"bumped"}
	return h.N()
}

// Handle is exported; the fields below it are not (P3's shape: github.com/ugorji/go/codec's Decoder over decoderShared).
type Handle struct{ holder }

func NewHandle(s string) Handle { return Handle{holder{dec{s}}} }

// Namer is exported, but it is reached through an unexported struct embed.
type Namer interface{ Name() string }

type named string

func (n named) Name() string { return "name " + string(n) }

type mid struct{ Namer }

// Box is exported over a hidden struct that embeds an exported interface.
type Box struct{ mid }

func NewBox(s string) Box { return Box{mid{named(s)}} }

// Decoder is an exported interface that Handle, and anything embedding it, satisfies through the hidden fields.
type Decoder interface{ Decode() string }

// namer is unexported; Hidden embeds it directly (the subagent read's FINDING 2 shape).
type namer interface{ Name() string }

// Hidden is exported over an unexported interface embed.
type Hidden struct{ namer }

func NewHidden(s string) Hidden { return Hidden{named(s)} }

// Gen is an exported generic struct over the unexported interface embed: DG, defined over Gen[int] in main, takes
// the Decode that Gen promotes through it.
type Gen[T any] struct{ decoderI }

func NewGen[T any](s string) Gen[T] { return Gen[T]{dec{s}} }

// Direct declares Decode itself: beside an embed that promotes Decode from deeper, Go calls Direct's.
type Direct struct{}

func (Direct) Decode() string { return "Direct.Decode" }

// NBox declares Name and, on its pointer, Bump: beside a local embed that reaches both one level deeper, Go calls
// NBox's (the account-A reviewer's FOUND 3 shape).
type NBox struct{ S string }

func (b NBox) Name() string { return "NBox.Name " + b.S }

func (b *NBox) Bump() int {
	b.S += "+"
	return len(b.S)
}
