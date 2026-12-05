// Package lib declares the element type for the cross-package rows: Set needs its receiver box (it returns the
// receiver), Bump takes its receiver by reference only.
package lib

// Elem is one array element.
type Elem struct{ N int }

// Set copies x into v and returns v, so the converted method needs v's box.
func (v *Elem) Set(x *Elem) *Elem {
	v.N = x.N
	return v
}

// Bump adds k to v in place.
func (v *Elem) Bump(k int) { v.N += k }

// Fill sets every element of e through the pointer-to-array parameter, inside the declaring package.
func Fill(e *[3]Elem, base int) {
	for i := range e {
		e[i].Set(&Elem{N: base + i})
	}
}
