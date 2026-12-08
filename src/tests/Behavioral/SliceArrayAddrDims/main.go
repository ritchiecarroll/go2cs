// SliceArrayAddrDims guards the length of an array reached through a slice, a map or a named slice
// whose value carries none: a nil or empty slice of arrays behind a pointer to its variable, `new` of
// one, a map of arrays, and the encoding/gob and reflect paths that read it (MakeSlice, Set, Index).
// C# spells every Go [N]T as array<T>, so the length rides the box the variable lives in
// (heap<T>(out ж<T>, params long[]) and @newOfDims<T>), the slice record a MakeSlice or a grow
// writes, and a pointer's pointee. Each line prints a length and size, or the decoded value, and
// must match go run.
//
// Not here, because the converted program refuses by name where Go answers: the type of a nil
// slice VALUE, reflect.TypeOf(s).Elem() for `var s [][4]int32` (no box and no record), and
// encoding/gob encoding one (docs/KnownIssues.md).
package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"reflect"
)

type Holder struct {
	A [][4]int32
	N int
}

type Named [][4]int32

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%-36s PANIC %v\n", name, r)
		}
	}()
	fmt.Printf("%-36s %s\n", name, f())
}

func enc(v any) *bytes.Buffer {
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(v); err != nil {
		panic("enc: " + err.Error())
	}
	return &buf
}

func dec(buf *bytes.Buffer, out any) string {
	if err := gob.NewDecoder(buf).Decode(out); err != nil {
		return "dec err: " + err.Error()
	}
	return fmt.Sprint(reflect.ValueOf(out).Elem().Interface())
}

func lenOf(t reflect.Type) string { return fmt.Sprint(t.Len(), " ", t.Size()) }

func main() {
	// Finding 1: the element array reached through a pointer to a variable.
	var s [][4]int32
	try("&s nil var Elem.Elem", func() string { return lenOf(reflect.TypeOf(&s).Elem().Elem()) })
	s2 := [][4]int32{}
	try("&s2 empty literal Elem.Elem", func() string { return lenOf(reflect.TypeOf(&s2).Elem().Elem()) })
	s3 := make([][4]int32, 2)
	try("&s3 make Elem.Elem", func() string { return lenOf(reflect.TypeOf(&s3).Elem().Elem()) })
	s4 := [][4]int32{{1, 2}}
	try("&s4 literal Elem.Elem", func() string { return lenOf(reflect.TypeOf(&s4).Elem().Elem()) })
	var s5 [][4]int32
	s5 = append(s5, [4]int32{7})
	try("&s5 appended Elem.Elem", func() string { return lenOf(reflect.TypeOf(&s5).Elem().Elem()) })
	try("s3 value Elem", func() string { return lenOf(reflect.TypeOf(s3).Elem()) })
	var m map[string][4]int32
	try("&m nil map Elem.Elem", func() string { return lenOf(reflect.TypeOf(&m).Elem().Elem()) })
	var pp *[][4]int32 = &s3
	try("pp := &s3 Elem.Elem", func() string { return lenOf(reflect.TypeOf(pp).Elem().Elem()) })
	h := new([][4]int32)
	try("new([][4]int32) Elem.Elem", func() string { return lenOf(reflect.TypeOf(h).Elem().Elem()) })
	var n Named
	try("&n named Elem.Elem", func() string { return lenOf(reflect.TypeOf(&n).Elem().Elem()) })
	try("Holder field A Elem", func() string { return lenOf(reflect.TypeOf(Holder{}).Field(0).Type.Elem()) })

	// The gob round trip (the acceptance) and finding 3 (a struct field).
	data := [][4]int32{{1, 2, 3, 4}, {5, 6, 7, 8}}
	var g1 [][4]int32
	try("gob [][4]int32 into nil var", func() string { return dec(enc(data), &g1) })
	g2 := [][4]int32{}
	try("gob [][4]int32 into empty literal", func() string { return dec(enc(data), &g2) })
	var g3 [][4]int32
	try("gob empty into nil var", func() string { return dec(enc([][4]int32{}), &g3) })
	var g4 Holder
	try("gob Holder empty A into struct", func() string { return dec(enc(Holder{N: 3}), &g4) })
	var g5 Holder
	try("gob Holder into struct", func() string { return dec(enc(Holder{A: data, N: 3}), &g5) })
	g6 := &Holder{}
	try("gob Holder into *struct field", func() string { return dec(enc(Holder{A: data, N: 3}), g6) })
	var g7 Named
	try("gob Named into named var", func() string { return dec(enc(Named(data)), &g7) })
	var g8 [4]int32
	try("gob [4]int32 into var", func() string { return dec(enc([4]int32{9, 8, 7, 6}), &g8) })
	var g9 map[string][4]int32
	try("gob map[string][4]int32 into var", func() string {
		return dec(enc(map[string][4]int32{"k": {1, 2, 3, 4}}), &g9)
	})

	// The reflect operations under finding 3's panic, without gob.
	var r Holder
	try("reflect Set field A", func() string {
		v := reflect.ValueOf(&r).Elem().Field(0)
		v.Set(reflect.ValueOf(data))
		return fmt.Sprint(r.A)
	})
	var r2 Holder
	try("reflect MakeSlice+Index.Set into A", func() string {
		v := reflect.ValueOf(&r2).Elem().Field(0)
		v.Set(reflect.MakeSlice(v.Type(), 2, 2))
		v.Index(1).Set(reflect.ValueOf([4]int32{5, 6, 7, 8}))
		v.Index(0).Index(2).SetInt(3)
		return fmt.Sprint(r2.A, v.Index(0).CanAddr(), v.Index(0).Index(2).CanAddr())
	})
	var r3 [][4]int32
	try("reflect MakeSlice+Index.Set into &var", func() string {
		v := reflect.ValueOf(&r3).Elem()
		v.Set(reflect.MakeSlice(v.Type(), 2, 2))
		v.Index(1).Index(3).SetInt(4)
		return fmt.Sprint(r3, v.Index(1).CanAddr())
	})
}
