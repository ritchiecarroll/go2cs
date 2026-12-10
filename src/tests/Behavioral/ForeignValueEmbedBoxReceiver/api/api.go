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

// Tagged promotes a value-receiver method: the control.
type Tagged struct {
	meta.Label
	N int
}
