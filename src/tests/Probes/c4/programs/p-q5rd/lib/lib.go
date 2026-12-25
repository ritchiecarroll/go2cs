package lib

import "unsafe"

type T struct {
	N int32
	A [4]byte
	M [2][3]uint16
}

func From(p unsafe.Pointer) *T { return (*T)(p) }

type GUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

func Reg(g *GUID) uintptr { return uintptr(unsafe.Pointer(g)) }

type Prop struct {
	ID  GUID
	PID uint32
}
