package lib

import "unsafe"

type Mreq struct {
	Addr [4]byte
	Peer [4]byte
	If   int32
}
type GUID struct {
	Data1 uint32
	Data4 [8]byte
}

func Bytes(m *Mreq) *[12]byte { return (*[12]byte)(unsafe.Pointer(m)) }
func From(b *[12]byte) *Mreq  { return (*Mreq)(unsafe.Pointer(b)) }
func FromG(b *[12]byte) *GUID { return (*GUID)(unsafe.Pointer(b)) }
