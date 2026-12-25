package main

import (
	"fmt"
	"unsafe"

	"P35G/lib"
)

type holder struct {
	none lib.None
	set  lib.Set
	done lib.Done
	mk   lib.Make
	ptr  lib.Ptr
	two  lib.Two
	es   lib.ES
	sl   lib.Slice
}

func kind(v lib.Any) string {
	switch v.(type) {
	case lib.None:
		return "none"
	case lib.EmptyStruct:
		return "es"
	case lib.Slice:
		return "slice"
	case lib.Bytes:
		return "bytes"
	case lib.Err:
		return "err"
	case lib.Ptr:
		return "ptr"
	case lib.Two:
		return "two"
	}
	return "other"
}

func main() {
	h := holder{set: lib.Set{"a": {}}, done: make(lib.Done, 1), mk: func() lib.None { return lib.None{} }, ptr: new(lib.None), es: lib.ES{N: 3}, sl: lib.NewSlice(4)}
	h.set["b"] = h.mk()
	h.done <- h.none
	v, ok := <-h.done
	fmt.Println(1, len(h.set), v, ok, h.none == struct{}{}, h.two == lib.Two{}, *h.ptr, h.es.N, h.sl.L)
	fmt.Println(2, kind(h.none), kind(h.es), kind(h.sl), kind(lib.Bytes("x")), kind(lib.Fail("f")), kind(h.ptr), kind(h.two), kind(struct{}{}), kind(1))

	var r lib.Rune = 'x'
	var c lib.Cx = complex(1, 2)
	var s lib.Str = "s"
	n := 5
	up := lib.Up(&n)
	var w lib.Word = uintptr(up)
	keys := lib.Keys[int]{}.Add(1).Add(2).Add(1)
	_, has := keys[2]
	fmt.Println(3, string(r), real(c), s+"t", *(*int)(up), w != 0, len(keys), has, unsafe.Sizeof(h.none))
	fmt.Printf("4 %T %T %T %T %v\n", h.none, h.set, h.es, keys, []lib.None{{}, {}})
}
