package lib

import "unsafe"

type Header struct {
	Data unsafe.Pointer
	Len  int
	Cap  int
}

type Num struct {
	Data     uintptr
	Len, Cap int
}

func SetLen(h *Header, n int) { h.Len = n }

func View(b *[]byte) *Header { return (*Header)(unsafe.Pointer(b)) }
