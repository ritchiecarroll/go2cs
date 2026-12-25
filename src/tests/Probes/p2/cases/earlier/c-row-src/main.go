// The element lengths of a slice whose element is a POINTER that reaches an unnamed array: `[]*[4]int{nil}` has
// nothing to observe, so the lengths must be recorded where the slice is made (P2-DIMS-FOLLOWON, the c type level).
// Each line prints Go's answer; a panic prints PANIC. Controls: a live element, a named array, a named slice of
// arrays, and appends onto a slice of arrays.
package main

import (
	"fmt"
	"reflect"
)

type quad [4]int32

type PS []*[4]int

type NS [][4]int

type holder struct {
	S []*[4]int
}

func line(tag string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(tag, "PANIC")
		}
	}()
	fmt.Println(tag, f())
}

func made() []*[4]int {
	return []*[4]int{nil}
}

func main() {
	sl := []*[4]int{nil}
	line("c1 literal Elem().Elem()", func() any { return reflect.TypeOf(sl).Elem().Elem().String() })
	line("c2 literal Elem().Elem().Len()", func() any { return reflect.TypeOf(sl).Elem().Elem().Len() })
	line("c3 control: element TypeOf(sl[0])", func() any { return reflect.TypeOf(sl[0]).Elem().Len() })
	live := []*[4]int{new([4]int)}
	line("c5 control: live element", func() any { return reflect.TypeOf(live).Elem().Elem().Len() })
	line("c6 ValueOf(sl).Index(0)", func() any { return reflect.ValueOf(sl).Index(0).Type().Elem().Len() })
	mk := make([]*[4]int, 2)
	line("c7 make Elem().Elem().Len()", func() any { return reflect.TypeOf(mk).Elem().Elem().Len() })
	line("c8 make Index(1)", func() any { return reflect.ValueOf(mk).Index(1).Type().Elem().Len() })
	nest := []*[2][3]int{nil}
	line("c9 nested pointee", func() any { return reflect.TypeOf(nest).Elem().Elem().Elem().Len() })
	pp := []**[4]int{nil}
	line("c10 pointer to pointer", func() any { return reflect.TypeOf(pp).Elem().Elem().Elem().Len() })
	ps := PS{nil}
	line("c11 named slice PS{nil}", func() any { return reflect.TypeOf(ps).Elem().Elem().Len() })
	q := []*quad{nil}
	line("c12 control: named array", func() any { return reflect.TypeOf(q).Elem().Elem().Len() })
	line("c13 resliced sl[:1]", func() any { return reflect.TypeOf(sl[:1]).Elem().Elem().Len() })
	h := holder{S: []*[4]int{nil}}
	line("c15 field value Index(0)", func() any { return reflect.ValueOf(h).Field(0).Index(0).Type().Elem().Len() })
	line("c16 identity nil vs live", func() any { return reflect.TypeOf(sl) == reflect.TypeOf(live) })
	line("c17 %T", func() any { return fmt.Sprintf("%T", sl) })
	var e any = sl
	line("c19 through any Index(0)", func() any { return reflect.ValueOf(e).Index(0).Type().Elem().Len() })
	var t []*[4]int
	t = []*[4]int{nil}
	line("c20 assigned literal", func() any { return reflect.TypeOf(t).Elem().Elem().Len() })
	line("c21 returned literal", func() any { return reflect.TypeOf(made()).Elem().Elem().Len() })
	ns := NS{{}}
	line("d1 control: named slice of arrays", func() any { return reflect.TypeOf(ns).Elem().Len() })
	line("d2 control: empty NS{}", func() any { return reflect.TypeOf(NS{}).Elem().Len() })
	ac := make([]*[4]int, 0, 4)
	ac = append(ac, nil)
	line("d5 append within capacity", func() any { return reflect.TypeOf(ac).Elem().Elem().Len() })
	ap := append([][4]int{}, [4]int{})
	line("d7 control: append [][4]int", func() any { return reflect.TypeOf(ap).Elem().Len() })
}
