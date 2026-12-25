package main

import "unsafe"

type holder struct {
	p P
	h H
}

func (h *holder) flip() (uintptr, P, H) {
	h.h = H(h.p)
	return uintptr(h.p) + 0, P(h.h), H(h.p) &^ 0
}

func off(p P, n uintptr) P { return P(uintptr(p) + n) }

func cmp(a, b P) bool { return uintptr(a) < uintptr(b) && uintptr(a)%8 == 0 }

func direct(x *int) bool {
	return uintptr(P(x)) == uintptr(unsafe.Pointer(x)) && uintptr((P(x))) == uintptr(P(unsafe.Pointer(x)))
}

func words(x *int) (H, bool) {
	return H(uintptr(P(x))) &^ H(uintptr(P(x))), P(uintptr(unsafe.Pointer(x))) == P(x)
}
