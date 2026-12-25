package main

import (
	"fmt"
	"nw1/lib"
	"unsafe"
)

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic")
		}
	}()
	fmt.Println(n, f())
}

type K4 struct{ K [4]byte }

func gen[T any](p unsafe.Pointer) *T { return (*T)(p) }
func main() {
	buf := []byte{1, 0, 0, 0, 5, 0, 0, 0, 6, 0, 0, 0}
	tp := (*lib.Tokens)(unsafe.Pointer(&buf[0]))
	fmt.Println(tp.Count)
	try("all", func() any { return tp.All() })
	try("elem", func() any { return tp.Arr[0].A })
	s := [][4]byte{{1, 2, 3, 4}, {5, 6, 7, 8}}
	try("k4", func() any { return *(*[]K4)(unsafe.Pointer(&s)) })
	try("u32", func() any { i := [][2]int32{{1, -1}}; return *(*[][2]uint32)(unsafe.Pointer(&i)) })
	a4 := [4]int{1, 2, 3, 4}
	g := gen[[2]int](unsafe.Pointer(&a4))
	try("gen len", func() any { return len(g[:]) })
	*g = [2]int{9, 9}
	fmt.Println(a4)
	n4 := []string{"a", "b", "c", "d"}
	b := (*[1 << 10]string)(unsafe.Pointer(&n4[0]))
	fmt.Println(any(b) == any((*[4]string)(n4)), b[1])
	k := [2][3]byte{{1, 2, 3}, {4, 5, 6}}
	try("inner", func() any { return *(*[2][4]byte)(unsafe.Pointer(&k)) })
}
