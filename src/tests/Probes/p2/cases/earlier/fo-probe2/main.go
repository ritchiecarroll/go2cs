package main

import (
	"fmt"
	"reflect"
)

type quad [4]int

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC")
		}
	}()
	fmt.Println(name, f())
}

func main() {
	try("k1 TypeFor[*map[[2]int32]bool] Elem.Key.Len", func() any { return reflect.TypeFor[*map[[2]int32]bool]().Elem().Key().Len() })
	try("k2 TypeFor[map[[2]int32][3]byte]", func() any {
		t := reflect.TypeFor[map[[2]int32][3]byte]()
		return fmt.Sprint(t.String(), " ", t.Key().Len(), " ", t.Elem().Len())
	})
	try("k3 TypeFor == TypeOf(make)", func() any { return reflect.TypeFor[map[[3]byte]string]() == reflect.TypeOf(make(map[[3]byte]string)) })
	m := make(map[[2]int32]bool)
	try("k4 TypeOf(&m).Elem.Key.Len", func() any { return reflect.TypeOf(&m).Elem().Key().Len() })
	var pm *map[[2]int32]bool
	try("k5 var pm *map Elem.Key.Len", func() any { return reflect.TypeOf(pm).Elem().Key().Len() })
	try("k6 TypeFor[[]map[[2]int32]bool] Elem.Key.Len", func() any { return reflect.TypeFor[[]map[[2]int32]bool]().Elem().Key().Len() })
	try("k7 TypeFor[map[[2]quad]int] Key.Elem.Len", func() any { return reflect.TypeFor[map[[2]quad]int]().Key().Elem().Len() })
	try("k8 MapOf(TypeFor key) == TypeFor map", func() any {
		return reflect.MapOf(reflect.TypeFor[[3]byte](), reflect.TypeFor[string]()) == reflect.TypeFor[map[[3]byte]string]()
	})
	try("k9 New(TypeFor map).Elem.Type.Key.Len", func() any { return reflect.New(reflect.TypeFor[map[[3]byte]string]()).Elem().Type().Key().Len() })
	try("k10 MakeMap(TypeFor map) SetMapIndex len", func() any {
		v := reflect.MakeMap(reflect.TypeFor[map[[3]byte]string]())
		v.SetMapIndex(reflect.ValueOf([3]byte{1, 2, 3}), reflect.ValueOf("x"))
		return v.Len()
	})
}
