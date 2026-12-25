package main

import (
	"fmt"
	"reflect"
)

func row(name string, v any, want reflect.Type) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC")
		}
	}()
	t := reflect.TypeOf(v)
	fmt.Println(name, t.String(), t == want)
}

func main() {
	sa := reflect.TypeOf([][2]byte{})
	psa := reflect.PointerTo(sa)
	a2 := reflect.TypeOf([2]byte{})

	row("1 [][2]byte{{1,2}}", [][2]byte{{1, 2}}, sa)
	row("1b [][2]byte{}", [][2]byte{}, sa)
	row("1c [][2]byte(nil)", [][2]byte(nil), sa)
	var sn [][2]byte
	row("1d var sn [][2]byte", sn, sa)
	row("2 [2]byte", [2]byte{}, a2)
	row("3 new([2]byte)", new([2]byte), reflect.PointerTo(a2))
	row("4 new([]byte)", new([]byte), reflect.TypeOf(new([]byte)))
	row("5 new([][2]byte)", new([][2]byte), psa)
	row("6 &[][2]byte{{1,2}}", &[][2]byte{{1, 2}}, psa)
	v7 := reflect.New(sa).Interface()
	row("7 reflect.New(sa).Interface()", v7, psa)
	p8 := v7.(*[][2]byte)
	row("8 asserted and re-boxed", p8, psa)
	row("10 new([]([2]byte))", new([]([2]byte)), psa)
	s6 := [][2]byte{{1, 2}}
	ps6 := &s6
	row("6b &s, s live", ps6, psa)
	var pn *[][2]byte
	row("12 var pn *[][2]byte (nil)", pn, psa)
	row("13 (*[][2]byte)(nil)", (*[][2]byte)(nil), psa)
	fmt.Println("11", sa.Elem(), sa.Elem().Len(), psa.Elem().Elem().Len())
	fmt.Printf("14 %%T nil slice %T, %%T new %T\n", sn, new([][2]byte))
	var x any = sn
	switch x.(type) {
	case [][2]byte:
		fmt.Println("15 type switch nil slice: [][2]byte")
	default:
		fmt.Println("15 type switch nil slice: default")
	}
}
