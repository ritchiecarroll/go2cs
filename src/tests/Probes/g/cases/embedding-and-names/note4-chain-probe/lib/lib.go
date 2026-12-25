// Package lib holds exported structs whose promoted methods come from fields this package does not export.
package lib

import "PromotedThroughExportedForeignEmbed/lib2"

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

type chainHolder struct{ lib2.Inner }

// Chain is exported over a hidden struct that embeds lib2's exported Inner, itself over lib2's unexported decI.
type Chain struct{ chainHolder }

func NewChain(s string) Chain { return Chain{chainHolder{lib2.NewInner(s)}} }
