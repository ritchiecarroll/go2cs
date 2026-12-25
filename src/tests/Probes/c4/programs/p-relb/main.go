package main

import (
	"fmt"
	"unsafe"
)

func try(n string, f func() any) {
	defer func() { if r := recover(); r != nil { fmt.Println(n, "panic") } }()
	fmt.Println(n, f())
}

type PT *int
type withPT struct { a PT; b int }
type withIP struct { a *int; b int }
type LU struct { Lo uint32; Hi int32; A uint32 }
type TP struct { Count uint32; Arr [1]LU }

func (t *TP) All() []LU { return unsafe.Slice(&t.Arr[0], t.Count) }

func one() any { return struct{ L []struct{ N int } }{[]struct{ N int }{{1}}} }
func two() any { return struct{ P *struct{ N int } }{&struct{ N int }{1}} }

func main() {
	n := 7
	try("view a", func() any { w := withPT{&n, 5}; v := (*withIP)(unsafe.Pointer(&w)); return *v.a })
	try("tp", func() any { b := []byte{1, 0, 0, 0, 2, 0, 0, 0, 3, 0, 0, 0, 4, 0, 0, 0}; return (*TP)(unsafe.Pointer(&b[0])).Count })
	try("anon sl", func() any { _, ok := one().(struct{ L []struct{ N int } }); return ok })
	try("anon p", func() any { _, ok := two().(struct{ P *struct{ N int } }); return ok })
}
