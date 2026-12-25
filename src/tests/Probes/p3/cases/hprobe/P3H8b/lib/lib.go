package lib

import "unsafe"

// Header is a slice header another package stores through.
type Header struct {
	Data unsafe.Pointer
	Len  int
	Cap  int
}

// View makes the header view; the conversion is here, not in the caller's package.
func View(b *[]byte) *Header { return (*Header)(unsafe.Pointer(b)) }

type hidden struct{ *Header }

// Wrap holds a header through an unexported embed.
type Wrap struct{ hidden }

// NewWrap wraps a view of b.
func NewWrap(b *[]byte) *Wrap { return &Wrap{hidden{View(b)}} }
