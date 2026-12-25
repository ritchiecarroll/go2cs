package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"reflect"
	"sync/atomic"
	"unsafe"
)

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			fmt.Println(n, "panic", s[:min(len(s), 60)])
		}
	}()
	fmt.Println(n, f())
}

type quad [4]int32
type P *[4]int
type P2 P
type PM *map[[2]int32]bool
type Plain[T any] struct{ V T }
type Two[T any] struct{ A [2]T }
type S struct{ F func([7]byte) }
type SR struct{ F func() [4]int16 }
type FR func() [3]int

func (S) M(a [2]int) [3]int { return [3]int{} }

type Item struct{}
type PF struct{ F []map[[2]int]bool }
type G2[T any] struct {
	K T
	N string
}

func tf[T any]() reflect.Type      { return reflect.TypeFor[T]() }
func tv[T any](v T) reflect.Type   { return reflect.TypeOf(v) }
func js[T any](v T, s string) (T, error) { err := json.Unmarshal([]byte(s), &v); return v, err }
func gb[T any](v T) error          { return gob.NewEncoder(&bytes.Buffer{}).Encode(v) }
func fsl(a [][2]int)               {}
func fvr(a ...[2]int)              {}
func fmp(a map[[2]int]bool)        {}

func L(t reflect.Type) int { return t.Len() }

type PT *int
type withPT struct {
	a PT
	b int
}
type withIP struct {
	a *int
	b int
}

func main() {
	try("01 tf", func() any { return L(tf[[4]int]()) })
	try("02 quad", func() any { return L(reflect.TypeFor[[2]quad]()) })
	try("02n", func() any { return reflect.TypeFor[[2]quad]().String() })
	try("03 P2", func() any { var q P2; return L(reflect.TypeOf(q).Elem()) })
	try("04 uns", func() any { return L(reflect.TypeOf((*[2][3]int32)(unsafe.Pointer(nil))).Elem()) })
	try("04b uns", func() any { var u uintptr; return L(reflect.TypeOf((*[2]string)(unsafe.Pointer(u))).Elem()) })
	try("05 tv", func() any { return L(tv([][4]int32(nil)).Elem()) })
	try("05b tv", func() any { return L(tv([]*[4]int(nil)).Elem().Elem()) })
	try("06 app", func() any { return L(reflect.TypeOf(append([]*[4]int{}, nil)).Elem().Elem()) })
	try("06b arr", func() any { return L(reflect.TypeOf([2]*[4]int{}).Elem().Elem()) })
	try("07 map", func() any { return L(tv(map[string][4]int(nil)).Elem()) })
	try("08 key", func() any { return L(reflect.TypeFor[[]map[[2]int]bool]().Elem().Key()) })
	try("08b new", func() any { return L(reflect.TypeOf(new(map[[2]int]bool)).Elem().Key()) })
	try("08c q", func() any { q := new(map[[2]int]bool); return L(reflect.TypeOf(q).Elem().Key()) })
	try("09 inner", func() any { var a [2][][3]int; return L(reflect.TypeOf(&a).Elem().Elem().Elem()) })
	try("10 PM", func() any { var pm PM; return L(reflect.TypeOf(pm).Elem().Key()) })
	try("11 Plain", func() any { return L(reflect.TypeOf(Plain[[3]int]{}).Field(0).Type) })
	try("11b Two", func() any { return reflect.TypeOf(Two[[3]int]{}).Field(0).Type.String() })
	try("12 field func", func() any { return L(reflect.TypeOf(S{}).Field(0).Type.In(0)) })
	try("13 ptr func", func() any { var g func([8]byte); return L(reflect.TypeOf(&g).Elem().In(0)) })
	try("14 mv", func() any { var s S; return L(reflect.TypeOf(s.M).In(0)) })
	try("14b mv", func() any { var s S; return reflect.TypeOf(s.M).String() })
	try("14c me", func() any { return L(reflect.TypeOf(S.M).In(1)) })
	try("15 sl", func() any { return L(reflect.TypeOf(fsl).In(0).Elem()) })
	try("16 var", func() any { return L(reflect.TypeOf(fvr).In(0).Elem()) })
	try("17 mp", func() any { return L(reflect.TypeOf(fmp).In(0).Key()) })
	try("18 nil", func() any { var f func([2]int); return L(reflect.TypeOf(f).In(0)) })
	try("18n nil", func() any { var f func([2]int); return reflect.TypeOf(f).String() })
	try("19 chan T", func() any { return fmt.Sprintf("%T", Plain[<-chan *Item]{}) })
	try("19b chan F", func() any { return reflect.TypeOf(Plain[<-chan *Item]{}).Field(0).Type.ChanDir().String() })
	try("20 json", func() any { v, err := js[[][2]int](nil, "[[1,2]]"); return fmt.Sprint(v, err) })
	try("20b json", func() any { var a [2][][2]int; err := json.Unmarshal([]byte("[[[1,2]],[]]"), &a); return fmt.Sprint(a, err) })
	try("20c json", func() any { var a [2][][2]int; err := json.Unmarshal([]byte("[[1,2]]"), &a[0]); return fmt.Sprint(a, err) })
	try("21 gob", func() any { return gb([][4]int32(nil)) })
	try("22 out tf", func() any { return L(reflect.TypeFor[func() [3]int]().Out(0)) })
	try("22b FR", func() any { return L(reflect.TypeFor[FR]().Out(0)) })
	try("22c nil", func() any { var g func() [3]int; return L(reflect.TypeOf(g).Out(0)) })
	try("22d field", func() any { return L(reflect.TypeOf(SR{}).Field(0).Type.Out(0)) })
	try("22e elem", func() any { s := []func() [2]int{func() [2]int { return [2]int{} }}; return L(reflect.TypeOf(s).Elem().Out(0)) })
	try("22f ff", func() any { return L(reflect.TypeFor[func() func() [2]int]().Out(0).Out(0)) })
	try("22g in", func() any { return L(reflect.TypeFor[func([3]int)]().In(0)) })
	try("22h name", func() any { return reflect.TypeFor[func() [3]int]().String() })
	try("22i val", func() any { f := func() [3]int { return [3]int{} }; return L(reflect.TypeOf(FR(f)).Out(0)) })
	var s []map[[2]int]bool
	try("23 nil", func() any { return reflect.TypeOf(s) == reflect.TypeOf(PF{}).Field(0).Type })
	try("23b", func() any { return reflect.TypeOf(s).String() })
	try("23c", func() any { return L(reflect.TypeOf(s).Elem().Key()) })
	try("23d", func() any { return reflect.TypeOf([2]map[[4]int]bool{}).String() })
	try("23e", func() any { return reflect.TypeOf(append(s, nil)).String() })
	try("23f", func() any { return reflect.TypeOf([]map[[2]int]bool{}).String() })

	g := G2[[3]byte]{[3]byte{1, 2, 3}, "n"}
	try("24 inst", func() any { return len((*G2[[4]byte])(unsafe.Pointer(&g)).K[:]) })
	n := 7
	w := withPT{&n, 5}
	v := (*withIP)(unsafe.Pointer(&w))
	try("25 b", func() any { v.b++; return w.b })
	try("25b a", func() any { return *v.a })
	try("25c all", func() any { return (*v).b })
	pp := [2]PT{&n, &n}
	try("25d arr", func() any { return *(*[2]*int)(unsafe.Pointer(&pp))[1] })
	x := 1
	vs := struct{ p, q *int }{p: &x}
	try("26 first", func() any { return (*int)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&vs)))) == &x })
	var p *int
	try("27 one", func() any { *(*unsafe.Pointer)(unsafe.Pointer(&p)) = unsafe.Pointer(&x); return p == &x })
	p = nil
	try("27b var", func() any { a := (*unsafe.Pointer)(unsafe.Pointer(&p)); *a = unsafe.Pointer(&x); return p == &x })
	p = nil
	try("27c fn", func() any { st(((*unsafe.Pointer)(unsafe.Pointer(&p))), unsafe.Pointer(&x)); return p == &x })
	p = nil
	try("27d fv", func() any { f := atomic.StorePointer; f((*unsafe.Pointer)(unsafe.Pointer(&p)), unsafe.Pointer(&x)); return p == &x })
	p = nil
	try("27e at", func() any { atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&p)), unsafe.Pointer(&x)); return p == &x })
	h := func() int { fmt.Print("h "); return 1 }
	gg := func() (int, int) { fmt.Print("g "); return 1, 2 }
	g2 := func() (int, int) { fmt.Print("g2 "); return 1, 2 }
	f := func(a, b int) int { fmt.Print("f "); return a }
	ok := func() bool { fmt.Print("ok "); return true }
	try("28", func() any { a, b := func() (bool, int) { return h() == f(gg()) && ok(), f(g2()) }(); return fmt.Sprint(a, b) })
}
func st(a *unsafe.Pointer, v unsafe.Pointer) { *a = v }
