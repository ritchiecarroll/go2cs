package main

import (
	"fmt"
	"reflect"
)

type quad [4]int32

type PS []*[4]int

type holder struct {
	S []*[4]int
}

func try(tag string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(tag, "PANIC")
		}
	}()
	fmt.Println(tag, f())
}

func main() {
	sl := []*[4]int{nil}
	try("c1 literal TypeOf.Elem.Elem", func() any { return reflect.TypeOf(sl).Elem().Elem().String() })
	try("c2 literal Elem.Elem.Len", func() any { return reflect.TypeOf(sl).Elem().Elem().Len() })
	try("c3 element TypeOf(sl[0]).Elem.Len", func() any { return reflect.TypeOf(sl[0]).Elem().Len() })
	s2 := []*[4]int{new([4]int)}
	try("c5 live element literal", func() any { return reflect.TypeOf(s2).Elem().Elem().Len() })
	try("c6 ValueOf.Index(0).Type.Elem.Len", func() any { return reflect.ValueOf(sl).Index(0).Type().Elem().Len() })
	mk := make([]*[4]int, 2)
	try("c7 make Elem.Elem.Len", func() any { return reflect.TypeOf(mk).Elem().Elem().Len() })
	try("c8 make Index(1).Type.Elem.Len", func() any { return reflect.ValueOf(mk).Index(1).Type().Elem().Len() })
	nest := []*[2][3]int{nil}
	try("c9 nested Elem.Elem.Elem.Len", func() any { return reflect.TypeOf(nest).Elem().Elem().Elem().Len() })
	pp := []**[4]int{nil}
	try("c10 ptr-ptr Elem.Elem.Elem.Len", func() any { return reflect.TypeOf(pp).Elem().Elem().Elem().Len() })
	ps := PS{nil}
	try("c11 named slice PS{nil}", func() any { return reflect.TypeOf(ps).Elem().Elem().Len() })
	q := []*quad{nil}
	try("c12 named array control", func() any { return reflect.TypeOf(q).Elem().Elem().Len() })
	try("c13 resliced sl[:1]", func() any { return reflect.TypeOf(sl[:1]).Elem().Elem().Len() })
	ap := append([]*[4]int{}, nil)
	try("c14 append onto empty literal", func() any { return reflect.TypeOf(ap).Elem().Elem().Len() })
	h := holder{S: []*[4]int{nil}}
	try("c15 field Index(0)", func() any { return reflect.ValueOf(h).Field(0).Index(0).Type().Elem().Len() })
	try("c16 identity vs live", func() any { return reflect.TypeOf(sl) == reflect.TypeOf(s2) })
	try("c17 %T", func() any { return fmt.Sprintf("%T", sl) })
	arr := [2]*[4]int{}
	try("c18 array of ptr Index(0)", func() any { return reflect.ValueOf(arr).Index(0).Type().Elem().Len() })
	var e any = sl
	try("c19 through any Index(0)", func() any { return reflect.ValueOf(e).Index(0).Type().Elem().Len() })
}
