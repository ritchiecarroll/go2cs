// Package hoplib declares the types CrossPackagePointerEmbedHop embeds by pointer from another package.
package hoplib

type C struct{ N int }

func (c *C) Inc() { c.N++ }

type Emb struct{ S C }

type EI struct{ In Emb }

// Session holds the pointer that a value embed in another package crosses.
type Session struct{ *EI }
