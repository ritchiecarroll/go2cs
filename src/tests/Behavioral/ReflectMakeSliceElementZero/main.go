// ReflectMakeSliceElementZero guards the Go zero value of the ELEMENTS reflect builds without a
// composite literal: reflect.MakeSlice's whole backing (length and spare capacity), a sized
// array's elements under reflect.New, and the storage reflect's Grow and Append add when they
// reallocate. An element whose zero value must be constructed -- an
// unnamed fixed-size array, or a struct holding one -- has to arrive with its length and its own
// backing, exactly as `make([]T, n)` builds it. json-iterator's Test_symmetric reaches this through
// gofuzz's MakeSlice of [][4]T and reflect2's UnsafeGetIndex (element address).
package main

import (
	"fmt"
	"reflect"
)

type S4 struct {
	N int
	A [4]bool
}

type Grid struct {
	G [2][3]int8
}

type B4 [4]bool

func describe(label string, v reflect.Value) {
	fmt.Printf("%s: %v len=%d\n", label, v.Type(), v.Len())
}

func main() {
	// (a) an unnamed array element: every element is a [4]bool of length 4 with its own storage.
	section("a", func() {
		sa := reflect.MakeSlice(reflect.TypeOf([][4]bool{}), 2, 2)
		describe("a elem0", sa.Index(0))
		describe("a elem1", sa.Index(1))
		sa.Index(1).Index(3).SetBool(true)
		fmt.Println("a value:", sa.Interface())
		pa := (*[4]bool)(sa.Index(0).Addr().UnsafePointer())
		pa[2] = true
		fmt.Println("a after write through elem0's address:", sa.Interface())
	})

	// (b) a struct element holding an array field.
	section("b", func() {
		sb := reflect.MakeSlice(reflect.TypeOf([]S4{}), 2, 2)
		describe("b elem1.A", sb.Index(1).Field(1))
		pb := (*[4]bool)(sb.Index(1).Field(1).Addr().UnsafePointer())
		pb[0] = true
		fmt.Printf("b after write through elem1.A's address: %+v\n", sb.Interface())
	})

	// (c) a nested array inside a struct element.
	section("c", func() {
		sc := reflect.MakeSlice(reflect.TypeOf([]Grid{}), 1, 1)
		describe("c elem0.G", sc.Index(0).Field(0))
		describe("c elem0.G[1]", sc.Index(0).Field(0).Index(1))
		sc.Index(0).Field(0).Index(1).Index(2).SetInt(7)
		fmt.Printf("c value: %+v\n", sc.Interface())
	})

	// (d) spare capacity is zeroed too: Go allocates and zeroes cap elements.
	section("d", func() {
		sd := reflect.MakeSlice(reflect.TypeOf([][4]int32{}), 1, 3)
		full := sd.Slice(0, 3)
		describe("d elem2 (beyond len)", full.Index(2))
		full.Index(2).Index(1).SetInt(5)
		fmt.Println("d value over cap:", full.Interface())
	})

	// (e) a named array element keeps its own zero handling and reads the same.
	section("e", func() {
		se := reflect.MakeSlice(reflect.TypeOf([]B4{}), 2, 2)
		describe("e elem1", se.Index(1))
		fmt.Println("e value:", se.Interface())
	})

	// (f) a sized array under reflect.New: each struct element carries its array field.
	section("f", func() {
		pf := reflect.New(reflect.TypeOf([2]S4{}))
		describe("f elem1.A", pf.Elem().Index(1).Field(1))
		ff := (*[4]bool)(pf.Elem().Index(1).Field(1).Addr().UnsafePointer())
		ff[3] = true
		fmt.Printf("f value: %+v\n", pf.Elem().Interface())
	})

	// (g) elements are distinct storage: element addresses differ and writes do not alias.
	section("g", func() {
		sg := reflect.MakeSlice(reflect.TypeOf([][4]bool{}), 3, 3)
		p0 := sg.Index(0).Addr().UnsafePointer()
		p1 := sg.Index(1).Addr().UnsafePointer()
		fmt.Println("g distinct element addresses:", p0 != p1)
		(*[4]bool)(p1)[0] = true
		fmt.Println("g value:", sg.Interface())
	})

	// (h) the converted make() of the same shapes, as the control.
	section("h", func() {
		m := make([]S4, 2)
		m[1].A[2] = true
		fmt.Printf("h make control: %+v %d\n", m, len(make([][4]bool, 2)[1]))
	})

	// (i) Grow past the capacity, then SetLen over the new storage: the grown elements are zero arrays.
	section("i", func() {
		pv := reflect.New(reflect.TypeOf([][4]bool{})).Elem()
		pv.Set(reflect.MakeSlice(pv.Type(), 1, 1))
		pv.Grow(3)
		pv.SetLen(4)
		describe("i elem3", pv.Index(3))
		pi := (*[4]bool)(pv.Index(3).Addr().UnsafePointer())
		pi[1] = true
		fmt.Println("i value:", pv.Interface())
	})

	// (j) Append past the capacity with a struct element holding an array field.
	section("j", func() {
		sj := reflect.MakeSlice(reflect.TypeOf([]S4{}), 1, 1)
		sj = reflect.Append(sj, reflect.Zero(reflect.TypeOf(S4{})))
		last := sj.Index(1)
		describe("j elem1.A", last.Field(1))
		pj := (*[4]bool)(last.Field(1).Addr().UnsafePointer())
		pj[3] = true
		fmt.Printf("j value: %+v\n", sj.Interface())
	})

	// (k) Grow on a struct-element slice: the spare elements SetLen exposes carry their array field.
	section("k", func() {
		pk := reflect.New(reflect.TypeOf([]S4{})).Elem()
		pk.Grow(2)
		pk.SetLen(2)
		describe("k elem1.A", pk.Index(1).Field(1))
		pk.Index(1).Field(1).Index(2).SetBool(true)
		fmt.Printf("k value: %+v\n", pk.Interface())
	})
}

// section runs one case and reports a panic by its message, so one case's failure does not hide the next.
func section(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name+": panic:", r)
		}
	}()
	f()
}
