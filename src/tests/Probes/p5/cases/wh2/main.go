package main

import (
	"bytes"
	"fmt"
	"reflect"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"unsafe"
)

type rec struct{ a, b, c uintptr }
type mix struct {
	p *int
	n uintptr
	m uintptr
}

var pkgWords = []uintptr{10, 11, 12}
var pkgArr = [3]uintptr{10, 11, 12}
var pkgStr = "0123456789abcdefghijklmnopqrstuvwxyz"

func try(name string, f func() string) {
	if len(os.Args) > 1 && !strings.HasPrefix(name, os.Args[1]+" ") {
		return
	}
	defer func() {
		if e := recover(); e != nil {
			s := fmt.Sprint(e)
			if len(s) > 70 {
				s = s[:70]
			}
			fmt.Println(name, "PANIC", s)
		}
	}()
	fmt.Println(name, f())
}

// the word at n is 11 and the program's own
func six(name string, num func() uintptr, back func() uintptr) {
	set := func(v uintptr) { *(*uintptr)(unsafe.Pointer(num())) = v }
	try(name+" load", func() string {
		return fmt.Sprint(uintptr(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(num())))))
	})
	try(name+" plain load", func() string { return fmt.Sprint(uintptr(*(*unsafe.Pointer)(unsafe.Pointer(num())))) })
	try(name+" store", func() string {
		atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(num())), unsafe.Pointer(uintptr(22)))
		return fmt.Sprint(back())
	})
	try(name+" plain store", func() string {
		*(*unsafe.Pointer)(unsafe.Pointer(num())) = unsafe.Pointer(uintptr(23))
		return fmt.Sprint(back())
	})
	try(name+" swap", func() string {
		set(24)
		o := atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(num())), unsafe.Pointer(uintptr(25)))
		return fmt.Sprint(uintptr(o), back())
	})
	try(name+" cas", func() string {
		set(26)
		o := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(num())), unsafe.Pointer(uintptr(26)), unsafe.Pointer(uintptr(27)))
		return fmt.Sprint(o, back())
	})
	try(name+" reset", func() string { set(11); return fmt.Sprint(back()) })
}

func main() {
	for round := range 2 {
		fmt.Println("round", round)
		ws := []uintptr{10, 11, 12}
		w1 := func() uintptr { return ws[1] }
		six("SliceHeader", func() uintptr { return (*reflect.SliceHeader)(unsafe.Pointer(&ws)).Data + 8 }, w1)
		six("SliceData", func() uintptr { return uintptr(unsafe.Pointer(unsafe.SliceData(ws))) + 8 }, w1)
		six("Add", func() uintptr { return uintptr(unsafe.Add(unsafe.Pointer(&ws[0]), 8)) }, w1)
		six("elem0+8", func() uintptr { return uintptr(unsafe.Pointer(&ws[0])) + 8 }, w1)
		six("elem2-8", func() uintptr { return uintptr(unsafe.Pointer(&ws[2])) - 8 }, w1)
		six("firstword", func() uintptr { return *(*uintptr)(unsafe.Pointer(&ws)) + 8 }, w1)
		six("threewords", func() uintptr { return (*[3]uintptr)(unsafe.Pointer(&ws))[0] + 8 }, w1)
		six("reflect.Pointer", func() uintptr { return reflect.ValueOf(ws).Pointer() + 8 }, w1)
		six("reflect.UnsafePointer", func() uintptr { return uintptr(reflect.ValueOf(ws).UnsafePointer()) + 8 }, w1)
		six("reflect.elem.Pointer", func() uintptr { return reflect.ValueOf(&ws[1]).Pointer() }, w1)
		six("subslice", func() uintptr { t := ws[1:]; return (*reflect.SliceHeader)(unsafe.Pointer(&t)).Data }, w1)
		six("empty", func() uintptr { t := ws[:0]; return (*reflect.SliceHeader)(unsafe.Pointer(&t)).Data + 8 }, w1)
		six("pkgslice", func() uintptr { return (*reflect.SliceHeader)(unsafe.Pointer(&pkgWords)).Data + 8 }, func() uintptr { return pkgWords[1] })
		six("pkgarr", func() uintptr { return uintptr(unsafe.Pointer(&pkgArr)) + 8 }, func() uintptr { return pkgArr[1] })
		six("pkgarrelem", func() uintptr { return uintptr(unsafe.Pointer(&pkgArr[0])) + 8 }, func() uintptr { return pkgArr[1] })
		arr := [3]uintptr{10, 11, 12}
		a1 := func() uintptr { return arr[1] }
		six("arr", func() uintptr { return uintptr(unsafe.Pointer(&arr)) + 8 }, a1)
		six("arrslice", func() uintptr { t := arr[:]; return (*reflect.SliceHeader)(unsafe.Pointer(&t)).Data + 8 }, a1)
		arr = [3]uintptr{10, 11, 13}
		six("arrassigned", func() uintptr { return uintptr(unsafe.Pointer(&arr)) + 8 }, a1)
		r := rec{10, 11, 12}
		r1 := func() uintptr { return r.b }
		six("rec", func() uintptr { return uintptr(unsafe.Pointer(&r)) + 8 }, r1)
		six("recfield", func() uintptr { return uintptr(unsafe.Pointer(&r.a)) + 8 }, r1)
		six("recreflect", func() uintptr { return reflect.ValueOf(&r).Pointer() + 8 }, r1)
		rs := []rec{{1, 2, 3}, {10, 11, 12}}
		six("recs", func() uintptr { return (*reflect.SliceHeader)(unsafe.Pointer(&rs)).Data + 32 }, func() uintptr { return rs[1].b })
		bs := make([]byte, 32)
		bs[8] = 11
		b1 := func() uintptr { return *(*uintptr)(unsafe.Pointer(&bs[8])) }
		six("bytes", func() uintptr { return (*reflect.SliceHeader)(unsafe.Pointer(&bs)).Data + 8 }, b1)
		six("StringHeader", func() uintptr {
			s := unsafe.String(&bs[0], 32)
			return (*reflect.StringHeader)(unsafe.Pointer(&s)).Data + 8
		}, b1)
		six("StringData", func() uintptr {
			s := unsafe.String(&bs[0], 32)
			return uintptr(unsafe.Pointer(unsafe.StringData(s))) + 8
		}, b1)
		six("stringword", func() uintptr { s := unsafe.String(&bs[0], 32); return *(*uintptr)(unsafe.Pointer(&s)) + 8 }, b1)
		var buf bytes.Buffer
		buf.Write(bs)
		six("buffer", func() uintptr { t := buf.Bytes(); return (*reflect.SliceHeader)(unsafe.Pointer(&t)).Data + 8 }, func() uintptr { t := buf.Bytes(); return *(*uintptr)(unsafe.Pointer(&t[8])) })
		n := uintptr(11)
		n1 := func() uintptr { return n }
		six("var", func() uintptr { return uintptr(unsafe.Pointer(&n)) }, n1)
		pn := &n
		six("ptrword", func() uintptr { return *(*uintptr)(unsafe.Pointer(&pn)) }, n1)
		var e any = pn
		six("eface", func() uintptr { return (*[2]uintptr)(unsafe.Pointer(&e))[1] }, n1)
		six("UnsafeAddr elem", func() uintptr { return reflect.ValueOf(ws).Index(1).UnsafeAddr() }, w1)
		six("UnsafeAddr field", func() uintptr { return reflect.ValueOf(&r).Elem().Field(1).UnsafeAddr() }, r1)
		mk := reflect.MakeSlice(reflect.TypeOf(ws), 3, 3).Interface().([]uintptr)
		mk[1] = 11
		six("MakeSlice", func() uintptr { return reflect.ValueOf(mk).Pointer() + 8 }, func() uintptr { return mk[1] })
		// strings are read only
		for i, s := range []string{pkgStr, "0123456789abcdefghijklmnopqrstuvwxyz", string(append([]byte(nil), pkgStr...)), pkgStr[8:]} {
			want := uintptr(0)
			for j := 7; j >= 0; j-- {
				want = want<<8 | uintptr(s[8+j])
			}
			try(fmt.Sprint("str", i, " hdr"), func() string {
				return fmt.Sprint(uintptr(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer((*reflect.StringHeader)(unsafe.Pointer(&s)).Data+8)))) == want)
			})
			try(fmt.Sprint("str", i, " data"), func() string {
				return fmt.Sprint(uintptr(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(unsafe.StringData(s))) + 8))) == want)
			})
			try(fmt.Sprint("str", i, " refl"), func() string {
				t := s
				return fmt.Sprint(uintptr(*(*unsafe.Pointer)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(&t)) + 8))) == want)
			})
		}
		// pointers: right or refused by name, never another word
		x, y := 5, 6
		ps := []unsafe.Pointer{unsafe.Pointer(&x), unsafe.Pointer(&y)}
		try("ptrs hdr", func() string {
			return fmt.Sprint(*(*unsafe.Pointer)(unsafe.Pointer((*reflect.SliceHeader)(unsafe.Pointer(&ps)).Data + 8)) == ps[1])
		})
		try("ptrs hdr atomic", func() string {
			return fmt.Sprint(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer((*reflect.SliceHeader)(unsafe.Pointer(&ps)).Data+8))) == ps[1])
		})
		try("ptrs refl", func() string {
			return fmt.Sprint(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(reflect.ValueOf(ps).Pointer()+8))) == ps[1])
		})
		qs := []*int{&x, &y}
		try("intptrs hdr", func() string {
			return fmt.Sprint(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer((*reflect.SliceHeader)(unsafe.Pointer(&qs)).Data+8))) == unsafe.Pointer(&y))
		})
		m := mix{&x, 11, 12}
		m1 := func() uintptr { return m.n }
		six("mix.n", func() uintptr { return uintptr(unsafe.Pointer(&m.n)) }, m1)
		six("mix+off", func() uintptr { return uintptr(unsafe.Pointer(&m)) + unsafe.Offsetof(m.n) }, m1)
		runtime.GC()
	}
}
