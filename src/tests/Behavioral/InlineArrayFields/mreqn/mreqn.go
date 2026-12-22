// Package mreqn declares a struct its own package converts whole through unsafe.Pointer, the shape of x/sys/unix's
// IPMreqn, so its arrays are held inline (go.arrays members) for every package that uses it.
package mreqn

import "unsafe"

type Mreqn struct {
	Multiaddr [4]byte
	Address   [4]byte
	Ifindex   int32
}

// Bytes is the view that admits Mreqn: Go's own 12 bytes.
func Bytes(m *Mreqn) []byte {
	return (*[12]byte)(unsafe.Pointer(m))[:]
}

// Rows holds an array of arrays inline, and Prop holds a struct with inline arrays by value.
type Rows struct {
	Cells [2][3]uint16
	N     uint32
}

func ViewRows(p unsafe.Pointer) *Rows { return (*Rows)(p) }

type Prop struct {
	Req Mreqn
	PID uint32
}
