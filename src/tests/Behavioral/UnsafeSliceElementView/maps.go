package main

import (
	"fmt"
	"reflect"
	"strings"
	"unsafe"
)

// A map read as a map of another type with one layout: Kubernetes' conversion-gen emits it for a ResourceList,
// `out.Limits = *(*core.ResourceList)(unsafe.Pointer(&in.Limits))`. Go has one map there, whichever type stores in it.

type NameA string
type NameB string

type Quantity struct {
	I int64
	F *int
	U string
}

type ListA map[NameA]Quantity
type ListB map[NameB]Quantity

type LimitsA struct {
	Name NameA
	List ListA
}
type LimitsB struct {
	Name NameB
	List ListB
}

type PairKeyA struct {
	K NameA
	N int
}
type PairKeyB struct {
	K NameB
	N int
}

type SignedA struct {
	M map[string]int
	N int32
}
type SignedB struct {
	M map[string]int
	N uint32
}

type EnvsB []EnvB
type Strs []Str

func maps() {
	try("map", func() any {
		m := map[NameA]Quantity{"cpu": {I: 1, U: "m"}, "mem": {I: 2}}
		v := *(*map[NameB]Quantity)(unsafe.Pointer(&m))
		read := fmt.Sprint(len(v), v["cpu"].I, v["cpu"].U, v["no"].I)
		v["new"] = Quantity{I: 3}
		delete(v, "mem")
		m["back"] = Quantity{I: 4}
		_, mem := m["mem"]
		return fmt.Sprint(read, " ", len(m), len(v), m["new"].I, v["back"].I, mem)
	})
	try("map, grown", func() any {
		m := map[NameA]int{}
		v := *(*map[NameB]int)(unsafe.Pointer(&m))
		for i := range 1000 {
			if i%2 == 0 {
				m[NameA(fmt.Sprint("k", i))] = i
			} else {
				v[NameB(fmt.Sprint("k", i))] = i
			}
		}
		same := 0
		for k, n := range m {
			if v[NameB(k)] == n {
				same++
			}
		}
		clear(v)
		return fmt.Sprint(same, len(m), len(v))
	})
	try("map, deleted in a range", func() any {
		m := map[NameA]int{"a": 1, "b": 2, "c": 3}
		v := *(*map[NameB]int)(unsafe.Pointer(&m))
		n := 0
		for k := range v {
			n++
			for o := range m {
				if string(o) != string(k) {
					delete(m, o)
				}
			}
		}
		return fmt.Sprint(n, len(v))
	})
	try("map, nil and through the pointer", func() any {
		var m map[NameA]int
		p := (*map[NameB]int)(unsafe.Pointer(&m))
		read := fmt.Sprint(*p == nil, len(*p), (*p)["a"])
		*p = map[NameB]int{"z": 5}
		m["y"] = 6
		return fmt.Sprint(read, m["z"], (*p)["y"])
	})
	try("map, key and element types", func() any {
		a := map[PairKeyA]EnvA{{"a", 1}: {"x", "1"}}
		b := *(*map[PairKeyB]EnvB)(unsafe.Pointer(&a))
		b[PairKeyB{"b", 2}] = EnvB{"y", "2"}
		c := map[string][]EnvA{"a": live()}
		d := *(*map[Str][]EnvB)(unsafe.Pointer(&c))
		d["a"][0].Name = "shared"
		e := map[int64]bool{-1: true}
		f := *(*map[uint64]bool)(unsafe.Pointer(&e))
		return fmt.Sprint(b[PairKeyB{"a", 1}], a[PairKeyA{"b", 2}], c, f[1<<64-1])
	})
	try("map, two steps", func() any {
		m := map[NameA]int{"a": 1}
		v := *(*map[string]int)(unsafe.Pointer(&m))
		w := *(*map[NameB]int)(unsafe.Pointer(&v))
		x := *(*map[NameA]int)(unsafe.Pointer(&w))
		w["b"], x["c"] = 2, 3
		return fmt.Sprint(m, v, w, x)
	})
	try("map in a struct", func() any {
		in := LimitsA{"n", ListA{"cpu": {I: 1}}}
		var out LimitsB
		out.List = *(*ListB)(unsafe.Pointer(&in.List))
		out.List["mem"] = Quantity{I: 2}
		whole := (*LimitsB)(unsafe.Pointer(&in))
		whole.List["disk"] = Quantity{I: 3}
		whole.Name = "renamed"
		return fmt.Sprint(in.Name, in.List["mem"].I, out.List["disk"].I, len(in.List))
	})
	try("slice of structs with a map", func() any {
		s := []LimitsA{{"n", ListA{"cpu": {I: 1}}}, {}}
		v := *(*[]LimitsB)(unsafe.Pointer(&s))
		v[0].List["mem"] = Quantity{I: 2}
		v[1].List = ListB{"new": {I: 3}}
		return fmt.Sprint(s[0].List["mem"].I, s[1].List["new"].I, v[0].Name)
	})
	try("map and reflect", func() any {
		m := map[NameA]int{"a": 1}
		v := *(*map[NameB]int)(unsafe.Pointer(&m))
		r := reflect.ValueOf(v)
		r.SetMapIndex(reflect.ValueOf(NameB("b")), reflect.ValueOf(2))
		return fmt.Sprint(r.Type(), r.Len(), m["b"], r.MapIndex(reflect.ValueOf(NameB("a"))), r.Pointer() == reflect.ValueOf(m).Pointer(),
			reflect.DeepEqual(v, map[NameB]int{"a": 1, "b": 2}), reflect.DeepEqual(v, map[NameB]int{"a": 1, "b": 3}))
	})
	try("map in an interface", func() any {
		m := map[NameA]int{"a": 1}
		var i any = *(*map[NameB]int)(unsafe.Pointer(&m))
		_, isA := i.(map[NameA]int)
		b, isB := i.(map[NameB]int)
		return fmt.Sprintf("%v %v %T %v", isA, isB, i, b)
	})
	try("a number beside a map", func() any {
		s := []SignedA{{map[string]int{"a": 1}, -1}}
		v := *(*[]SignedB)(unsafe.Pointer(&s))
		read := v[0].N
		v[0].N = 5
		return fmt.Sprint(read, v[0].M["a"], s[0].N)
	})
	try("a defined slice type", func() any {
		s, t := live(), []string{"a"}
		v := *(*EnvsB)(unsafe.Pointer(&s))
		v[0].Name = "defined"
		w := *(*Strs)(unsafe.Pointer(&t))
		w[0] = "b"
		return fmt.Sprint(s, t)
	})
	// Go reads it. A .NET reference to one type cannot be read as another, so go2cs refuses it by name.
	func() {
		defer func() {
			if r := recover(); r != nil && !strings.Contains(fmt.Sprint(r), "managed pointer with no address") {
				fmt.Println("map of pointers", r)
			}
		}()
		m := map[string]*EnvA{"a": {"x", "1"}}
		v := *(*map[string]*EnvB)(unsafe.Pointer(&m))
		if v["a"].Name != "x" {
			fmt.Println("map of pointers", v["a"].Name)
		}
	}()
}
