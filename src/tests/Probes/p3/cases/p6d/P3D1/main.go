package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"reflect"
)

type quad [4]int32

type M struct{}

func (M) Do(a [2]int) [3]int { return [3]int{} }

func f[T any]() reflect.Type { return reflect.TypeFor[T]() }

func show[T any](v T) string { return fmt.Sprintf("%T", any(v)) }

func try(label string, g func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label, "PANIC:", r)
		}
	}()
	fmt.Println(label, g())
}

func main() {
	try("01 TypeFor[[4]int] len", func() string { return fmt.Sprint(reflect.TypeFor[[4]int]().Len()) })
	try("02 TypeFor[[4]int] name", func() string { return reflect.TypeFor[[4]int]().String() })
	try("03 f[[4]int] len", func() string { return fmt.Sprint(f[[4]int]().Len()) })
	try("04 f[[4]int] name", func() string { return f[[4]int]().String() })
	try("05 TypeFor[[2]quad] len", func() string { return fmt.Sprint(reflect.TypeFor[[2]quad]().Len()) })
	try("06 TypeFor[[2]quad] name", func() string { return reflect.TypeFor[[2]quad]().String() })
	try("07 TypeFor[[2]quad] elem len", func() string { return fmt.Sprint(reflect.TypeFor[[2]quad]().Elem().Len()) })
	try("08 TypeFor[quad] len", func() string { return fmt.Sprint(reflect.TypeFor[quad]().Len()) })
	try("09 TypeFor[[2][4]int] len", func() string {
		t := reflect.TypeFor[[2][4]int]()
		return fmt.Sprint(t.Len(), t.Elem().Len(), t.String())
	})
	var m M
	try("10 method value %T", func() string { return fmt.Sprintf("%T", m.Do) })
	try("11 method value In(0) len", func() string { return fmt.Sprint(reflect.TypeOf(m.Do).In(0).Len()) })
	var nf func([2]int)
	try("12 nil func %T", func() string { return fmt.Sprintf("%T", nf) })
	try("13 nil func In(0) len", func() string { return fmt.Sprint(reflect.TypeOf(nf).In(0).Len()) })
	try("14 nil [][4]byte via T", func() string { return show[[][4]byte](nil) })
	try("15 TypeOf value", func() string { t := reflect.TypeOf([4]int{}); return fmt.Sprint(t.Len(), t.String()) })
	try("16 gob decode through address", func() string {
		var buf bytes.Buffer
		if err := gob.NewEncoder(&buf).Encode([][4]int32{{1, 2, 3, 4}, {5, 6, 7, 8}}); err != nil {
			return "encode: " + err.Error()
		}
		var s [][4]int32
		if err := gob.NewDecoder(&buf).Decode(&s); err != nil {
			return "decode: " + err.Error()
		}
		return fmt.Sprint(s)
	})
}
