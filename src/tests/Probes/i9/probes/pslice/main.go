package main

import (
	"fmt"
	"unsafe"
)

// protobuf's internal/impl pointer_unsafe.go: a repeated message field, a []*T, read and appended to as a []pointer.
type pointer struct{ p unsafe.Pointer }

func (p pointer) PointerSlice() []pointer     { return *(*[]pointer)(p.p) }
func (p pointer) AppendPointerSlice(v pointer) { *(*[]pointer)(p.p) = append(*(*[]pointer)(p.p), v) }
func (p pointer) StringSlice() *[]string      { return (*[]string)(p.p) }
func (p pointer) BytesSlice() *[][]byte       { return (*[][]byte)(p.p) }

type child struct{ Name string }
type msg struct {
	Kids  []*child
	Names []string
	Blobs [][]byte
}

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	for _, m := range []*msg{{}, {Kids: []*child{{"a"}, {"b"}}, Names: []string{"x"}, Blobs: [][]byte{{1}}}} {
		tag := fmt.Sprint(len(m.Kids))
		at := pointer{unsafe.Pointer(&m.Kids)}
		try(tag+" read", func() any {
			s := at.PointerSlice()
			names := ""
			for _, p := range s {
				names += (*child)(p.p).Name
			}
			return fmt.Sprint(len(s), s == nil, names)
		})
		try(tag+" write through an element", func() any {
			for _, p := range at.PointerSlice() {
				(*child)(p.p).Name += "!"
			}
			return fmt.Sprint(len(m.Kids) == 0 || m.Kids[0].Name == "a!")
		})
		try(tag+" append", func() any { c := &child{"c"}; at.AppendPointerSlice(pointer{unsafe.Pointer(c)}); return fmt.Sprint(len(m.Kids), m.Kids[len(m.Kids)-1] == c) })
		try(tag+" strings", func() any { s := (pointer{unsafe.Pointer(&m.Names)}).StringSlice(); *s = append(*s, "y"); return fmt.Sprint(m.Names) })
		try(tag+" bytes", func() any { s := (pointer{unsafe.Pointer(&m.Blobs)}).BytesSlice(); *s = append(*s, []byte{2}); return fmt.Sprint(m.Blobs) })
	}
}
