package nflib

import (
	"bytes"

	"ForeignSameNameValueEmbedIface/innerlib"
)

// Buffer has a NAMED field spelled like the struct (the converter emits it as ΔBuffer, as it does klog's embed) ahead
// of a real embed, from a third package, that supplies the same method. A named field promotes nothing: *Buffer's
// Write is Inner's.
type Buffer struct {
	Buffer bytes.Buffer
	innerlib.Inner
}

func (b *Buffer) Counts() (int, int) { return b.Inner.N(), b.Buffer.Len() }

// Outer is the same shape without the name collision: its named field Buffer is spelled like its type.
type Outer struct {
	Buffer bytes.Buffer
	innerlib.Inner
}

func (o *Outer) Counts() (int, int) { return o.Inner.N(), o.Buffer.Len() }
