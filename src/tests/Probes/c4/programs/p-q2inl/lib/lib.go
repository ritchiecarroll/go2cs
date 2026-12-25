package lib

import "unsafe"

type Req struct {
	Addr [4]byte
	Idx  int32
	B    [2]uint16
}

func Raw(r *Req) []byte { return (*[unsafe.Sizeof(*r)]byte)(unsafe.Pointer(r))[:] }
func From(p unsafe.Pointer) *Req { return (*Req)(p) }
