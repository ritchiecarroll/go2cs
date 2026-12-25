package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type quad [4]int

type I interface{ M() int }

type Arr4 [4]int

func (a Arr4) M() int { return len(a) }

type G[T any] [3]T

func (g G[T]) M() int { return len(g) }

type SA struct{ a [5]int16 }

func (s SA) M() int { return len(s.a) }

type SP struct{ p *[6]byte }

func (s SP) M() int { return 0 }

type P *[4]int

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC")
		}
	}()
	fmt.Println(name, f())
}

func desc(t reflect.Type) string {
	return fmt.Sprintf("%s size=%d len=%d", t.String(), t.Size(), t.Len())
}

func main() {
	// a. TypeFor of an unnamed array whose element is a named array
	ta := reflect.TypeFor[[2]quad]()
	try("a1 TypeFor[[2]quad] String", func() any { return ta.String() })
	try("a2 TypeFor[[2]quad] Size", func() any { return ta.Size() })
	try("a3 TypeFor[[2]quad] Len", func() any { return ta.Len() })
	try("a4 TypeFor[[2]quad] Align", func() any { return ta.Align() })
	try("a5 TypeFor[[2]quad] Zero.Len", func() any { return reflect.Zero(ta).Len() })
	try("a6 TypeFor[[2]quad] New.Elem.Index(1).Len", func() any { return reflect.New(ta).Elem().Index(1).Len() })
	try("a7 TypeFor[[3]int]", func() any { return desc(reflect.TypeFor[[3]int]()) })
	try("a8 TypeFor[[2][3]int]", func() any { return desc(reflect.TypeFor[[2][3]int]()) })
	try("a9 TypeFor[[2]quad]==TypeOf", func() any { return ta == reflect.TypeOf([2]quad{}) })

	// b. map keys that are arrays
	try("b1 TypeFor[map[[2]quad]int] String", func() any { return reflect.TypeFor[map[[2]quad]int]().String() })
	try("b2 TypeFor[map[[2]quad]int] Key.Len", func() any { return reflect.TypeFor[map[[2]quad]int]().Key().Len() })
	var mn map[[2]quad]int
	try("b3 typed nil map[[2]quad]int String", func() any { return reflect.TypeOf(mn).String() })
	try("b4 typed nil map[[2]quad]int Key.Len", func() any { return reflect.TypeOf(mn).Key().Len() })
	mm := make(map[[2]quad]int)
	try("b5 make map[[2]quad]int String", func() any { return reflect.TypeOf(mm).String() })
	ml := map[[2]quad]int{}
	try("b6 literal map[[2]quad]int String", func() any { return reflect.TypeOf(ml).String() })
	var mb map[[3]byte]string
	try("b7 typed nil map[[3]byte]string", func() any { return reflect.TypeOf(mb).String() + fmt.Sprint(" ", reflect.TypeOf(mb).Key().Len()) })
	try("b8 TypeFor[map[[3]byte]string]", func() any { return reflect.TypeFor[map[[3]byte]string]().String() })
	try("b9 TypeFor[map[string][3]byte] Elem.Len", func() any { return reflect.TypeFor[map[string][3]byte]().Elem().Len() })

	// c. nil element of a slice of pointers to arrays
	sl := []*[4]int{nil}
	try("c1 TypeOf(sl).Elem().Elem()", func() any { return reflect.TypeOf(sl).Elem().Elem().String() })
	try("c2 TypeOf(sl).Elem().Elem().Len", func() any { return reflect.TypeOf(sl).Elem().Elem().Len() })
	try("c3 TypeOf(sl[0]).Elem().Len", func() any { return reflect.TypeOf(sl[0]).Elem().Len() })
	var sn []*[4]int
	try("c4 nil slice TypeOf.Elem.Elem", func() any { return reflect.TypeOf(sn).Elem().Elem().String() })
	s2 := []*[4]int{new([4]int)}
	try("c5 non-nil elem TypeOf(s).Elem.Elem", func() any { return reflect.TypeOf(s2).Elem().Elem().String() })
	try("c6 ValueOf(sl).Index(0).Type().Elem().Len", func() any { return reflect.ValueOf(sl).Index(0).Type().Elem().Len() })

	// d. non-empty interfaces and a defined pointer type
	var i I = Arr4{}
	try("d1 I=Arr4 Len", func() any { return reflect.TypeOf(i).Len() })
	i = G[int]{}
	try("d2 I=G[int] Len", func() any { return reflect.TypeOf(i).String() + fmt.Sprint(" ", reflect.TypeOf(i).Len()) })
	i = SA{}
	try("d3 I=SA field Len", func() any { return reflect.TypeOf(i).Field(0).Type.Len() })
	i = SP{}
	try("d4 I=SP field Elem.Len", func() any { return reflect.TypeOf(i).Field(0).Type.Elem().Len() })
	try("d5 I=SP ValueOf.Field.Type.Elem.Len", func() any { return reflect.ValueOf(i).Field(0).Type().Elem().Len() })
	var ip I = (*Arr4)(nil)
	try("d6 I=(*Arr4)(nil) Elem.Len", func() any { return reflect.TypeOf(ip).Elem().Len() })
	var p P
	try("d7 var p P String", func() any { return reflect.TypeOf(p).String() })
	try("d8 var p P Elem.Len", func() any { return reflect.TypeOf(p).Elem().Len() })
	try("d9 TypeFor[P] Elem.Len", func() any { return reflect.TypeFor[P]().Elem().Len() })
	pp := P(&[4]int{1, 2, 3, 4})
	try("d10 P(&[4]int{}) Elem.Len", func() any { return reflect.TypeOf(pp).Elem().Len() })
	try("d11 P(nil) Elem.Len", func() any { return reflect.TypeOf(P(nil)).Elem().Len() })

	// e. To<T> from unsafe.Pointer
	var a1 [4]*int
	x := 7
	a1[2] = &x
	q1 := (*[4]*int)(unsafe.Pointer(&a1))
	try("e1 (*[4]*int) Elem.Len", func() any { return reflect.TypeOf(q1).Elem().Len() })
	try("e2 (*[4]*int) len and read", func() any { return fmt.Sprint(len(*q1), " ", *q1[2]) })
	a2 := [2]string{"x", "y"}
	q2 := (*[2]string)(unsafe.Pointer(&a2))
	try("e3 (*[2]string) Elem.Len", func() any { return reflect.TypeOf(q2).Elem().Len() })
	q2[1] = "z"
	try("e4 (*[2]string) write lands", func() any { return a2[1] })
	var a3 [2][3]int32
	q3 := (*[2][3]int32)(unsafe.Pointer(&a3))
	try("e5 (*[2][3]int32) Elem", func() any { return desc(reflect.TypeOf(q3).Elem()) })
	try("e6 (*[2][3]int32) Elem.Elem.Len", func() any { return reflect.TypeOf(q3).Elem().Elem().Len() })
	q3[1][2] = 9
	try("e7 (*[2][3]int32) write lands", func() any { return a3[1][2] })
	try("e8 (*[2][3]int32) ValueOf.Elem.Index(1).Len", func() any { return reflect.ValueOf(q3).Elem().Index(1).Len() })
}
