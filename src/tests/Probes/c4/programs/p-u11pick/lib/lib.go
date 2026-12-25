package lib

import "reflect"

func Pick[K, V any](k K, v V) V { return v }

func Ptr() uintptr { return reflect.ValueOf(Pick[int, struct{ A int }]).Pointer() }
