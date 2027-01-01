package wire

import (
	"fmt"
	"unsafe"
)

type Addr [4]byte

func (a Addr) String() string { return fmt.Sprintf("%d.%d.%d.%d", a[0], a[1], a[2], a[3]) }
func (a Addr) Is4() bool      { return a != Addr{} }
func (a *Addr) Set(s ...byte) { copy(a[:], s) }

type P struct{ X, Y int16 }
type Pts [2]P

func (p Pts) Sum() (s int) {
	for _, q := range p {
		s += int(q.X) + int(q.Y)
	}
	return
}
func (p *Pts) Move(d int16) {
	for i := range p {
		p[i].X += d
	}
}

type Header struct {
	Ver uint32
	Src Addr
	Dst Addr
	P   Pts
	Tab [2]Addr
}

func Parse(b []byte) *Header      { return (*Header)(unsafe.Pointer(&b[0])) }
func (h *Header) Swap()           { h.Src, h.Dst = h.Dst, h.Src }
func (h Header) Describe() string { return h.Src.String() + ">" + h.Dst.String() }
