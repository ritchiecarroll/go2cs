package main

import (
	"encoding/binary"
	"fmt"
	"unsafe"
)

type fileHandle struct {
	Bytes uint32
	Type  int32
}

type FileHandle struct{ *fileHandle }

func NewFileHandle(handleType int32, handle []byte) FileHandle {
	const hdrSize = unsafe.Sizeof(fileHandle{})
	buf := make([]byte, hdrSize+uintptr(len(handle)))
	copy(buf[hdrSize:], handle)
	fh := (*fileHandle)(unsafe.Pointer(&buf[0]))
	fh.Type = handleType
	fh.Bytes = uint32(len(handle))
	return FileHandle{fh}
}

func (fh *FileHandle) Size() int { return int(fh.fileHandle.Bytes) }

func (fh *FileHandle) Bytes() []byte {
	n := fh.Size()
	return unsafe.Slice((*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&fh.fileHandle.Type))+4)), n)
}

func (fh *FileHandle) Bytes2() []byte {
	return unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(&fh.fileHandle.Type), 4)), fh.Size())
}

type LUID struct {
	Low  uint32
	High int32
}

type LUIDAndAttributes struct {
	Luid       LUID
	Attributes uint32
}

type Tokenprivileges struct {
	PrivilegeCount uint32
	Privileges     [1]LUIDAndAttributes
}

func (p *Tokenprivileges) AllPrivileges() []LUIDAndAttributes {
	return (*[(1 << 27) - 1]LUIDAndAttributes)(unsafe.Pointer(&p.Privileges[0]))[:p.PrivilegeCount:p.PrivilegeCount]
}

func (p *Tokenprivileges) Slice() []LUIDAndAttributes {
	return unsafe.Slice(&p.Privileges[0], p.PrivilegeCount)
}

type header struct {
	Size uint16
	Kind uint16
	Path [1]uint16
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func fill() []byte {
	b := make([]byte, 4+3*12)
	binary.LittleEndian.PutUint32(b, 3)
	for i := 0; i < 9; i++ {
		binary.LittleEndian.PutUint32(b[4+4*i:], uint32(i+1))
	}
	return b
}

func main() {
	try("handle, a number", func() {
		fh := NewFileHandle(7, []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12})
		b := fh.Bytes()
		b[1] = 99
		fmt.Println("handle, a number", b, fh.Bytes()[1])
	})
	try("handle, unsafe.Add", func() {
		fh := NewFileHandle(7, []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12})
		b := fh.Bytes2()
		b[1] = 98
		fmt.Println("handle, unsafe.Add", b, fh.Bytes2()[1])
	})
	try("privileges, unsafe.Slice", func() {
		b := fill()
		tp := (*Tokenprivileges)(unsafe.Pointer(&b[0]))
		s := tp.Slice()
		s[2].Attributes = 77
		fmt.Println("privileges, unsafe.Slice", s, b[36:])
	})
	try("privileges, array pointer", func() {
		b := fill()
		tp := (*Tokenprivileges)(unsafe.Pointer(&b[0]))
		s := tp.AllPrivileges()
		s[2].Attributes = 78
		fmt.Println("privileges, array pointer", s, len(s), cap(s), b[36:])
	})
	try("path behind a header", func() {
		b := make([]byte, 32)
		binary.LittleEndian.PutUint16(b, 4)
		for i, c := range "path" {
			binary.LittleEndian.PutUint16(b[4+2*i:], uint16(c))
		}
		h := (*header)(unsafe.Pointer(&b[0]))
		u := unsafe.Slice(&h.Path[0], h.Size)
		v := unsafe.Slice((*uint16)(unsafe.Pointer(&h.Path[0])), h.Size)
		w := (*[1 << 29]uint16)(unsafe.Pointer(&h.Path[0]))[:h.Size:h.Size]
		fmt.Println("path behind a header", u, v, w)
	})
	try("registry, sliced at once", func() {
		data := []byte{'a', 0, 'b', 0, 'c', 0, 0, 0}
		u := (*[1 << 29]uint16)(unsafe.Pointer(&data[0]))[: len(data)/2 : len(data)/2]
		u[1] = 'B'
		fmt.Println("registry, sliced at once", u, data)
		v := []uint16{'x', 'y', 0}
		b := (*[1 << 29]byte)(unsafe.Pointer(&v[0]))[: len(v)*2 : len(v)*2]
		b[2] = 'Y'
		fmt.Println("registry, bytes", b, v)
	})
	try("registry, kept", func() {
		data := []byte{'a', 0, 'b', 0, 'c', 0, 0, 0}
		p := (*[1 << 29]uint16)(unsafe.Pointer(&data[0]))
		u := p[:len(data)/2]
		u[1] = 'B'
		fmt.Println("registry, kept", u, data)
		fmt.Println("registry, kept, an element", p[2])
		p[2] = 'C'
		fmt.Println("registry, kept, a store", data)
	})
	try("kept, one type", func() {
		data := []uint16{'a', 'b', 'c'}
		p := (*[1 << 29]uint16)(unsafe.Pointer(&data[0]))
		q := (*[1 << 29]uint16)(unsafe.Pointer(&data[1]))
		fmt.Println("kept, one type", p[:3], q[:2:2], p[1])
	})
	try("kept over a struct", func() {
		h := header{4, 5, [1]uint16{6}}
		p := (*[1 << 20]uint16)(unsafe.Pointer(&h))
		fmt.Println("kept over a struct", p[:3], p[1])
	})
}
