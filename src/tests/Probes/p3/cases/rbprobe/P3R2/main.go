// Review probe: forms of a header read back that are valid Go, one line each, so a form that is not carried shows.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type sliceHeader struct {
	data unsafe.Pointer
	len  int
	cap  int
}

type stringHeader struct {
	data unsafe.Pointer
	len  int
}

type wideHeader struct {
	data  unsafe.Pointer
	len   int
	cap   int
	extra int
}

type holder struct {
	id int
	h  sliceHeader
}

type pair struct {
	a, b int32
}

type named struct {
	name string
	n    int
}

var global reflect.SliceHeader

func show(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

func readParam(h *reflect.SliceHeader) []byte {
	return *(*[]byte)(unsafe.Pointer(h))
}

func readOwnParam(h *sliceHeader) []byte {
	return *(*[]byte)(unsafe.Pointer(h))
}

func readAny(p unsafe.Pointer) string {
	return *(*string)(p)
}

func main() {
	b := []byte("hello world")
	words := []string{"a", "b", "c", "d"}
	pairs := []pair{{1, 2}, {3, 4}, {5, 6}}
	people := []named{{"ann", 1}, {"bob", 2}, {"cy", 3}}
	var one int64 = 7
	var arr [4]int32
	st := struct {
		x int
		y int64
	}{1, 2}

	show("01 slice out of a string header", func() any {
		h := stringHeader{unsafe.Pointer(&b[0]), 5}
		v := *(*[]byte)(unsafe.Pointer(&h))
		return string(v)
	})
	show("02 append through the pointer", func() any {
		h := sliceHeader{unsafe.Pointer(&b[0]), 5, 11}
		p := (*[]byte)(unsafe.Pointer(&h))
		*p = append(*p, '!')
		return fmt.Sprint(h.len, " ", string(*p), " ", string(b))
	})
	show("03 store through the pointer", func() any {
		h := sliceHeader{unsafe.Pointer(&b[0]), 5, 11}
		p := (*[]byte)(unsafe.Pointer(&h))
		*p = b[6:]
		return fmt.Sprint(h.len, h.cap, h.data == unsafe.Pointer(&b[6]), " ", string(*p))
	})
	show("04 store a string through the pointer", func() any {
		h := stringHeader{unsafe.Pointer(&b[0]), 5}
		p := (*string)(unsafe.Pointer(&h))
		*p = "replaced"
		return fmt.Sprint(h.len, " ", *p)
	})
	show("05 three numbers in an array", func() any {
		h := [3]uintptr{uintptr(unsafe.Pointer(&b[0])), 5, 5}
		return string(*(*[]byte)(unsafe.Pointer(&h)))
	})
	show("06 header as a field", func() any {
		w := holder{1, sliceHeader{unsafe.Pointer(&b[6]), 5, 5}}
		return string(*(*[]byte)(unsafe.Pointer(&w.h)))
	})
	show("07 header as an element", func() any {
		hs := [2]sliceHeader{{unsafe.Pointer(&b[0]), 5, 5}, {unsafe.Pointer(&b[6]), 5, 5}}
		return string(*(*[]byte)(unsafe.Pointer(&hs[1])))
	})
	show("08 header from new", func() any {
		h := new(reflect.SliceHeader)
		h.Data, h.Len, h.Cap = uintptr(unsafe.Pointer(&b[0])), 5, 11
		return string(*(*[]byte)(unsafe.Pointer(h)))
	})
	show("09 header as a parameter", func() any {
		h := reflect.SliceHeader{Data: uintptr(unsafe.Pointer(&b[6])), Len: 5, Cap: 5}
		o := sliceHeader{unsafe.Pointer(&b[0]), 4, 4}
		return string(readParam(&h)) + " " + string(readOwnParam(&o))
	})
	show("10 header in a package variable", func() any {
		global = reflect.SliceHeader{Data: uintptr(unsafe.Pointer(&b[0])), Len: 5, Cap: 5}
		return string(*(*[]byte)(unsafe.Pointer(&global)))
	})
	show("11 a pointer to a header, carried as unsafe.Pointer", func() any {
		h := stringHeader{unsafe.Pointer(&b[6]), 5}
		return readAny(unsafe.Pointer(&h))
	})
	show("12 a longer struct", func() any {
		h := wideHeader{unsafe.Pointer(&b[0]), 5, 11, 99}
		v := *(*[]byte)(unsafe.Pointer(&h))
		return fmt.Sprint(string(v), cap(v))
	})
	show("13 slice header read as a string", func() any {
		h := reflect.SliceHeader{Data: uintptr(unsafe.Pointer(&b[0])), Len: 5, Cap: 11}
		return *(*string)(unsafe.Pointer(&h))
	})
	show("14 cap past the array", func() any {
		h := sliceHeader{unsafe.Pointer(&b[0]), 5, 100}
		v := *(*[]byte)(unsafe.Pointer(&h))
		return fmt.Sprint(len(v), cap(v), " ", string(v))
	})
	show("15 len past the array", func() any {
		h := sliceHeader{unsafe.Pointer(&b[0]), 20, 20}
		v := *(*[]byte)(unsafe.Pointer(&h))
		return fmt.Sprint(len(v), cap(v))
	})
	show("16 other elements, len past the array", func() any {
		h := sliceHeader{unsafe.Pointer(&pairs[0]), 100, 100}
		v := *(*[]byte)(unsafe.Pointer(&h))
		return fmt.Sprint(len(v), cap(v), v[0], v[4])
	})
	show("17 string len past the array", func() any {
		h := stringHeader{unsafe.Pointer(&b[0]), 30}
		return len(*(*string)(unsafe.Pointer(&h)))
	})
	show("18 nil data with a length", func() any {
		h := sliceHeader{nil, 3, 3}
		v := *(*[]byte)(unsafe.Pointer(&h))
		return fmt.Sprint(len(v), cap(v), v == nil)
	})
	show("19 nil data with a length, string", func() any {
		h := stringHeader{nil, 3}
		return len(*(*string)(unsafe.Pointer(&h)))
	})
	show("20 negative len", func() any {
		h := sliceHeader{unsafe.Pointer(&b[0]), -1, 5}
		v := *(*[]byte)(unsafe.Pointer(&h))
		return fmt.Sprint(len(v), cap(v))
	})
	show("21 len above cap", func() any {
		h := sliceHeader{unsafe.Pointer(&b[0]), 5, 2}
		v := *(*[]byte)(unsafe.Pointer(&h))
		return fmt.Sprint(len(v), cap(v))
	})
	show("22 zero len, data set", func() any {
		h := sliceHeader{unsafe.Pointer(&b[0]), 0, 11}
		v := *(*[]byte)(unsafe.Pointer(&h))
		w := append(v, 'H')
		return fmt.Sprint(len(v), cap(v), v == nil, " ", string(w), " ", string(b), " ", string(v[:cap(v)]))
	})
	show("23 zero len, zero cap, data set", func() any {
		h := sliceHeader{unsafe.Pointer(&b[0]), 0, 0}
		v := *(*[]byte)(unsafe.Pointer(&h))
		return fmt.Sprint(len(v), cap(v), v == nil)
	})
	show("24 a number that never was a pointer, not read", func() any {
		h := reflect.SliceHeader{Data: 0x7654321, Len: 1, Cap: 1}
		v := *(*[]byte)(unsafe.Pointer(&h))
		return fmt.Sprint(len(v), cap(v), v == nil)
	})
	show("25 strings by number", func() any {
		h := reflect.SliceHeader{Data: uintptr(unsafe.Pointer(&words[0])), Len: 3, Cap: 4}
		v := *(*[]string)(unsafe.Pointer(&h))
		v[0] = "A"
		return fmt.Sprint(v, cap(v), words)
	})
	show("26 strings by number, moved by one element", func() any {
		h := reflect.SliceHeader{Data: uintptr(unsafe.Pointer(&words[0])) + unsafe.Sizeof(words[0]), Len: 2, Cap: 3}
		v := *(*[]string)(unsafe.Pointer(&h))
		return fmt.Sprint(v, cap(v))
	})
	show("27 strings from another header, moved", func() any {
		wh := (*reflect.SliceHeader)(unsafe.Pointer(&words))
		h := reflect.SliceHeader{Data: wh.Data + 2*unsafe.Sizeof(words[0]), Len: 2, Cap: 2}
		return *(*[]string)(unsafe.Pointer(&h))
	})
	show("28 structs", func() any {
		h := sliceHeader{unsafe.Pointer(&pairs[1]), 2, 2}
		v := *(*[]pair)(unsafe.Pointer(&h))
		v[0].a = 30
		return fmt.Sprint(v, pairs)
	})
	show("29 structs with a string", func() any {
		h := sliceHeader{unsafe.Pointer(&people[1]), 2, 2}
		v := *(*[]named)(unsafe.Pointer(&h))
		v[1].name = "cyd"
		return fmt.Sprint(v, people)
	})
	show("30 one variable", func() any {
		h := sliceHeader{unsafe.Pointer(&one), 1, 1}
		v := *(*[]int64)(unsafe.Pointer(&h))
		v[0] = 9
		return fmt.Sprint(v, one)
	})
	show("31 an element of an array value", func() any {
		h := sliceHeader{unsafe.Pointer(&arr[1]), 2, 3}
		v := *(*[]int32)(unsafe.Pointer(&h))
		v[0], v[1] = 5, 6
		return fmt.Sprint(v, arr)
	})
	show("32 a field", func() any {
		h := sliceHeader{unsafe.Pointer(&st.y), 1, 1}
		v := *(*[]int64)(unsafe.Pointer(&h))
		v[0] = 8
		return fmt.Sprint(v, st.y)
	})
	show("33 header changed after the read", func() any {
		h := sliceHeader{unsafe.Pointer(&b[0]), 5, 11}
		v := *(*[]byte)(unsafe.Pointer(&h))
		h.len, h.data = 2, unsafe.Pointer(&b[6])
		w := *(*[]byte)(unsafe.Pointer(&h))
		return fmt.Sprint(string(v), " ", string(w))
	})
	show("34 the result of a result", func() any {
		h := sliceHeader{unsafe.Pointer(&b[0]), 5, 11}
		v := *(*[]byte)(unsafe.Pointer(&h))
		g := sliceHeader{unsafe.Pointer(&v[1]), 3, 3}
		t := stringHeader{unsafe.Pointer(&v[2]), 3}
		return string(*(*[]byte)(unsafe.Pointer(&g))) + " " + *(*string)(unsafe.Pointer(&t))
	})
	show("35 string to bytes and back", func() any {
		s := fmt.Sprint("round", " trip")
		sh := (*reflect.StringHeader)(unsafe.Pointer(&s))
		bh := reflect.SliceHeader{Data: sh.Data + 6, Len: 4, Cap: 4}
		v := *(*[]byte)(unsafe.Pointer(&bh))
		th := reflect.StringHeader{Data: uintptr(unsafe.Pointer(&v[1])), Len: 3}
		return string(v) + " " + *(*string)(unsafe.Pointer(&th))
	})
}
