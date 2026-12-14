// ReflectNilSliceDims guards the array lengths a nil [][N]T and a *[][N]T carry into an interface: the
// type word Go keeps for `[][2]byte(nil)`, for `*[][2]byte` from new, from &, from reflect.New, and for
// a nil map or slice whose key or element reaches arrays. C# spells every [N]T as array<T>, so a length
// survives only where a value, a backing, a store or a box carries it. Lines 1c, 1d, 14, b3, b4, b7 and c4 left the
// compared output at 6ce1d33ca5 while nothing carried a nil slice's or map's lengths; E2 brings them back, carried at
// the conversion to an interface (P2-DIMS-FOLLOWON E2). Lines e1-e3 pin that a LIVE one pays nothing for the lengths a
// nil one carries: built before the nil test, they cost two arrays at every crossing (P2-E2-ALLOC); e4 is the control.
// Lines e5 and e6 pin the same for a live pointer whose pointee names three lengths, or a key and a length.
// Lines e7-e9 pin that a NIL one with more lengths, or a key, crosses as cheaply as a nil with one: Go's convTslice
// answers a nil slice with no malloc, and a map is one pointer (P2-NIL-DIMS-ALLOC).
package main

import (
	"fmt"
	"reflect"
	"testing"
)

type quad [4]int

var sink any

// costs reports whether crossing a into an interface costs what crossing b does. Each pair below sets a live
// container whose static type names array lengths beside one whose type names none: in Go both cost the
// conversion alone, so the lengths a nil one carries must add nothing when the container is live.
func costs(a, b func()) bool {
	return testing.AllocsPerRun(100, a) == testing.AllocsPerRun(100, b)
}

func row(name string, v any, want reflect.Type) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC")
		}
	}()
	t := reflect.TypeOf(v)
	fmt.Println(name, t.String(), t == want)
}

func line(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC")
		}
	}()
	fmt.Println(name, f())
}

func main() {
	sa := reflect.TypeOf([][2]byte{})
	psa := reflect.PointerTo(sa)
	a2 := reflect.TypeOf([2]byte{})

	fmt.Println("-- controls")
	row("1 [][2]byte{{1,2}}", [][2]byte{{1, 2}}, sa)
	row("1b [][2]byte{}", [][2]byte{}, sa)
	row("2 [2]byte", [2]byte{}, a2)
	row("3 new([2]byte)", new([2]byte), reflect.PointerTo(a2))
	row("4 new([]byte)", new([]byte), reflect.TypeOf(new([]byte)))
	fmt.Println("11", sa.Elem(), sa.Elem().Len(), psa.Elem().Elem().Len())

	fmt.Println("-- a pointer to a slice of arrays")
	row("5 new([][2]byte)", new([][2]byte), psa)
	row("6 &[][2]byte{{1,2}}", &[][2]byte{{1, 2}}, psa)
	s6 := [][2]byte{{1, 2}}
	row("6b &s, s live", &s6, psa)
	row("10 new([]([2]byte))", new([]([2]byte)), psa)
	var pn *[][2]byte
	row("12 var pn *[][2]byte", pn, psa)
	row("13 (*[][2]byte)(nil)", (*[][2]byte)(nil), psa)

	fmt.Println("-- reflect.New")
	v7 := reflect.New(sa).Interface()
	row("7 reflect.New(sa).Interface()", v7, psa)
	p8 := v7.(*[][2]byte)
	row("8 asserted and re-boxed", p8, psa)
	v9 := reflect.New(sa)
	v9.Elem().Set(reflect.MakeSlice(sa, 0, 0))
	row("9a reflect.New, Set(MakeSlice), asserted, re-boxed", v9.Interface().(*[][2]byte), psa)
	mk := reflect.TypeOf(map[[2]int32]bool{})
	line("7m reflect.New(map[[2]int32]bool) key len", func() any {
		return reflect.TypeOf(reflect.New(mk).Interface()).Elem().Key().Len()
	})

	fmt.Println("-- a nil slice or map into an interface")
	row("1c [][2]byte(nil)", [][2]byte(nil), sa)
	var sn [][2]byte
	row("1d var sn [][2]byte", sn, sa)
	line("14 %T", func() any { return fmt.Sprintf("%T %T", sn, new([][2]byte)) })
	var x any = sn
	switch x.(type) {
	case [][2]byte:
		fmt.Println("15 type switch [][2]byte")
	default:
		fmt.Println("15 type switch default")
	}
	line("15b assert back, len and nil", func() any { s := x.([][2]byte); return fmt.Sprint(len(s), " ", s == nil) })
	var mn map[[2]quad]int
	row("b3 var mn map[[2]quad]int", mn, reflect.TypeOf(map[[2]quad]int{}))
	line("b4 nil map key len", func() any { return reflect.TypeOf(mn).Key().Len() })
	var mb map[[3]byte]string
	row("b7 var mb map[[3]byte]string", mb, reflect.TypeOf(map[[3]byte]string{}))
	var sp []*[4]int
	row("c4 var sp []*[4]int", sp, reflect.TypeOf([]*[4]int{new([4]int)}))

	fmt.Println("-- a live slice or map into an interface costs the conversion alone")
	lk := map[[2]byte]int{{1, 2}: 3}
	ls := map[string]int{"a": 3}
	fmt.Println("e1 live map, key lengths", costs(func() { sink = lk }, func() { sink = ls }))
	lv := map[string][2][3]int{"a": {}}
	fmt.Println("e2 live map, two value lengths", costs(func() { sink = lv }, func() { sink = ls }))
	s3 := make([][2][3][4]byte, 1)
	s0 := make([]int, 1)
	fmt.Println("e3 live slice, three element lengths", costs(func() { sink = s3 }, func() { sink = s0 }))
	s1 := make([][2]byte, 1)
	fmt.Println("e4 live slice, one element length", costs(func() { sink = s1 }, func() { sink = s0 }))
	p3 := new([2][3][4]byte)
	pk := &map[[2]byte][3]int{}
	pi := new(int)
	fmt.Println("e5 live pointer, three lengths", costs(func() { sink = p3 }, func() { sink = pi }))
	fmt.Println("e6 live pointer, a key and a length", costs(func() { sink = pk }, func() { sink = pi }))

	fmt.Println("-- a nil slice or map into an interface costs what a nil with one length does")
	var n1 [][2]byte
	var n3 [][2][3][4]byte
	fmt.Println("e7 nil slice, three element lengths", costs(func() { sink = n3 }, func() { sink = n1 }))
	var nm1 map[string][2]int
	var nm2 map[string][2][3]int
	fmt.Println("e8 nil map, two value lengths", costs(func() { sink = nm2 }, func() { sink = nm1 }))
	var nk map[[2]byte]int
	fmt.Println("e9 nil map, key lengths", costs(func() { sink = nk }, func() { sink = nm1 }))
}
