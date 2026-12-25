// Package lib holds exported types a consumer embeds.
package lib

type Decoder interface{ Decode() string }

type Direct struct{}

func (Direct) Decode() string { return "Direct.Decode" }

type Direct2 struct{}

func (Direct2) Decode() string { return "Direct2.Decode" }

type PDirect struct{ N int }

func (p *PDirect) Decode() string { p.N++; return "PDirect.Decode" }

// Wrap promotes Direct's Decode one level down.
type Wrap struct{ Direct }

type decoderI interface{ Decode() string }

type dec struct{ s string }

func (d dec) Decode() string { return "decoded " + d.s }

// Gen promotes Decode through an unexported interface embed.
type Gen[T any] struct{ decoderI }

func NewGen[T any](s string) Gen[T] { return Gen[T]{dec{s}} }
