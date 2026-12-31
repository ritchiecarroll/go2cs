// Package header makes the header of an interface variable from a pointer to it, and stores nothing.
package header

import "unsafe"

type Eface struct{ Rtype, Data unsafe.Pointer }

func Of(i *any) *Eface { return (*Eface)(unsafe.Pointer(i)) }

type Plain struct{ A, B unsafe.Pointer }

func PlainOf(p *Plain) *Plain { return p }
