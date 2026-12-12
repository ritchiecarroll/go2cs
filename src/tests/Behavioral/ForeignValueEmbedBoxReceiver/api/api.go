package api

import (
	"bytes"

	"ForeignValueEmbedBoxReceiver/meta"
)

// Pod embeds a struct from ANOTHER package by value, as every k8s API type embeds metav1.TypeMeta.
type Pod struct {
	meta.TypeMeta
	Name string
}

// Buf promotes bytes.Buffer's String, whose receiver converts as a heap box.
type Buf struct{ bytes.Buffer }

// Pair holds a NAMED *X field and a real *E embed, both declaring M. Go promotes only the embed's M
// (a named field promotes nothing), so *Pair meets meta.Mer through E.
type Pair struct {
	X *meta.X
	*meta.E
}

// Tagged promotes a value-receiver method: the control.
type Tagged struct {
	meta.Label
	N int
}
