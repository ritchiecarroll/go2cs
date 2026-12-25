// Type parameters and a nil slice of arrays: which uses are refused, one line a use.
package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

var data = []byte("[[1,2],[3,4]]")

type Pts [][2]int

type Box[T any] struct{ V T }

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

type List[T any] struct{ items []T }

func (l *List[T]) add(v T)                        { l.items = append(l.items, v) }
func (l *List[T]) last() T                        { return l.items[len(l.items)-1] }
func tname(v any) string                          { return fmt.Sprintf("%T", v) }
func elemLen(v any) int                           { return reflect.TypeOf(v).Elem().Len() }
func zeroElem(v any) string                       { return fmt.Sprint(reflect.Zero(reflect.TypeOf(v).Elem())) }
func ptrElemLen(p any) int                        { return reflect.TypeOf(p).Elem().Elem().Len() }
func tnameG[T any](v T) string                    { return fmt.Sprintf("%T", v) }
func lenG[T any](v T) int                         { return reflect.TypeOf(v).Elem().Len() }
func show[T any](v T) string                      { return fmt.Sprint(v) }
func ident[T any](v T) T                          { return v }
func zero[T any]() T                              { var z T; return z }
func count[T any](vs []T) int                     { return len(vs) }
func first[T any](vs []T) T                       { return vs[0] }
func mapOf[K comparable, V any](k K, v V) map[K]V { return map[K]V{k: v} }

var n int

func try(name string, f func() string) {
	n++
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%02d %s | PANIC %v\n", n, name, r)
		}
	}()
	fmt.Printf("%02d %s | %s\n", n, name, f())
}

func main() {
	x := [][2]int(nil)
	var y Pts
	m := map[string][3]int(nil)
	full := [][2]int{{1, 2}}
	try("%T in a plain helper", func() string { return fmt.Sprint(tname(x), tname(y), tname(&x), tname(m)) })
	try("element length in a plain helper", func() string { return fmt.Sprint(elemLen(x), elemLen(y), ptrElemLen(&x), ptrElemLen(&m)) })
	try("zero element in a plain helper", func() string { return fmt.Sprint(zeroElem(x), zeroElem(m)) })
	try("%T of a nil in a generic function", func() string { return tnameG(x) })
	try("%T of a named nil in a generic function", func() string { return tnameG(y) })
	try("%T of a full slice in a generic function", func() string { return tnameG(full) })
	try("element length in a generic function", func() string { return fmt.Sprint(lenG(x), lenG(y), lenG(full)) })
	try("Sprint of a nil in a generic function", func() string { return show(x) + show(full) + show(y) })
	try("a nil through a generic identity", func() string {
		z := ident(x)
		err := json.Unmarshal(data, &z)
		return fmt.Sprint(z, err)
	})
	try("a generic zero value", func() string {
		z := zero[[][2]int]()
		err := json.Unmarshal(data, &z)
		return fmt.Sprint(z, err, zero[[2]int](), zero[Pts]() == nil)
	})
	try("a generic box decoded as a whole", func() string {
		var b Box[[][2]int]
		err := json.Unmarshal([]byte(`{"V":[[1,2]]}`), &b)
		return fmt.Sprint(b, err)
	})
	try("a generic box, its field by address", func() string {
		var b Box[[][2]int]
		err := json.Unmarshal(data, &b.V)
		return fmt.Sprint(b, err)
	})
	try("a generic box of a map", func() string {
		var c Box[map[string][2]int]
		err := json.Unmarshal([]byte(`{"V":{"k":[5,6]}}`), &c)
		return fmt.Sprint(c, err)
	})
	try("a generic box of a named slice", func() string {
		var b Box[Pts]
		err := json.Unmarshal([]byte(`{"V":[[1,2]]}`), &b)
		return fmt.Sprint(b, err)
	})
	try("a generic box, no json", func() string {
		var b Box[[][2]int]
		b.V = append(b.V, [2]int{1, 2})
		c := Box[[][2]int]{}
		return fmt.Sprint(b, len(c.V), c.V == nil, b.V[0][1])
	})
	try("a generic box printed and marshalled", func() string {
		var b Box[[][2]int]
		out, err := json.Marshal(b)
		return fmt.Sprintf("%v %+v %s %v", b, b, out, err)
	})
	try("a generic pair and list", func() string {
		p := Pair[string, [][2]int]{"k", nil}
		var l List[[2]int]
		l.add([2]int{1, 2})
		var l2 List[[][2]int]
		l2.add(nil)
		l2.add([][2]int{{3, 4}})
		return fmt.Sprint(p, len(p.Val), l.last(), len(l2.items), l2.last(), l2.items[0] == nil)
	})
	try("generic helpers over slices of arrays", func() string {
		return fmt.Sprint(count(x), count(full), first(full), mapOf("k", [2]int{1, 2}), mapOf([2]int{1, 2}, x))
	})
	try("an array type argument itself", func() string {
		var b Box[[2]int]
		err := json.Unmarshal([]byte(`{"V":[7,8]}`), &b)
		return fmt.Sprint(b, err, tnameG([2]int{}), zero[[3]string]())
	})
}
