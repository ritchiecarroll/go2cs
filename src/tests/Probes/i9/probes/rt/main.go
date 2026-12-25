// One case per process: rt <case>. Without an argument it lists the cases.
package main

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
)

type dChan chan int
type dMap map[string]int
type dFunc func() int
type dSlice []int
type dInt int
type dString string

// the same shapes, each used once in compiled code as the map, slice or channel the case builds at run time
type uChan chan int
type uMap map[string]int
type uFunc func() int
type uSlice []int
type kChan chan int

type integer int
type arr [3]int
type sib [3]int
type recA struct{ A, B int }
type recB recA
type strA struct{ S string }
type strB strA
type ptrInt *int

type server struct{ name string }

func (s server) Name() string  { return s.name }
func (s server) Open() string  { return "open" }

type opener interface{ Open() string }

func use() int {
	a, b, c, d := map[int]uChan{}, map[int]uMap{}, map[int]uFunc{}, map[int]uSlice{}
	e := map[kChan]int{}
	f, g, h, i := make(chan uChan, 1), make(chan uMap, 1), make(chan uFunc, 1), make(chan uSlice, 1)
	return len(a) + len(b) + len(c) + len(d) + len(e) + len(f) + len(g) + len(h) + len(i)
}

func name(f any) string { return runtime.FuncForPC(reflect.ValueOf(f).Pointer()).Name() }

func main() {
	types := []struct {
		name string
		t    reflect.Type
		v    any
	}{
		{"dChan", reflect.TypeOf(dChan(nil)), make(dChan)}, {"dMap", reflect.TypeOf(dMap(nil)), dMap{"a": 1}}, {"dFunc", reflect.TypeOf(dFunc(nil)), dFunc(func() int { return 1 })},
		{"dSlice", reflect.TypeOf(dSlice(nil)), dSlice{1}}, {"dInt", reflect.TypeOf(dInt(0)), dInt(1)}, {"dString", reflect.TypeOf(dString("")), dString("s")},
		{"uChan", reflect.TypeOf(uChan(nil)), make(uChan)}, {"uMap", reflect.TypeOf(uMap(nil)), uMap{"a": 1}}, {"uFunc", reflect.TypeOf(uFunc(nil)), uFunc(func() int { return 1 })}, {"uSlice", reflect.TypeOf(uSlice(nil)), uSlice{1}},
	}
	intType := reflect.TypeOf(0)
	cases := map[string]func(){}
	var order []string
	add := func(n string, f func()) { cases[n] = f; order = append(order, n) }
	for _, x := range types {
		add("map-value-"+x.name, func() {
			m := reflect.MakeMap(reflect.MapOf(intType, x.t))
			m.SetMapIndex(reflect.ValueOf(1), reflect.ValueOf(x.v))
			fmt.Println(m.Len(), m.Type())
		})
		add("chan-of-"+x.name, func() {
			c := reflect.MakeChan(reflect.ChanOf(reflect.BothDir, x.t), 1)
			c.Send(reflect.ValueOf(x.v))
			fmt.Println(c.Len(), c.Type())
		})
		add("slice-of-"+x.name, func() {
			s := reflect.MakeSlice(reflect.SliceOf(x.t), 1, 1)
			s.Index(0).Set(reflect.ValueOf(x.v))
			fmt.Println(s.Len(), s.Type())
		})
		add("array-of-"+x.name, func() {
			a := reflect.New(reflect.ArrayOf(2, x.t)).Elem()
			a.Index(0).Set(reflect.ValueOf(x.v))
			fmt.Println(a.Len(), a.Type())
		})
	}
	add("map-key-dChan", func() {
		m := reflect.MakeMap(reflect.MapOf(reflect.TypeOf(dChan(nil)), intType))
		m.SetMapIndex(reflect.ValueOf(make(dChan)), reflect.ValueOf(1))
		fmt.Println(m.Len(), m.Type())
	})
	add("map-key-kChan", func() {
		m := reflect.MakeMap(reflect.MapOf(reflect.TypeOf(kChan(nil)), intType))
		m.SetMapIndex(reflect.ValueOf(make(kChan)), reflect.ValueOf(1))
		fmt.Println(m.Len(), m.Type())
	})
	add("map-key-dString", func() {
		m := reflect.MakeMap(reflect.MapOf(reflect.TypeOf(dString("")), intType))
		m.SetMapIndex(reflect.ValueOf(dString("a")), reflect.ValueOf(1))
		fmt.Println(m.Len(), m.Type())
	})
	n, a3, u3, ra, sa := 7, arr{1, 2, 3}, [3]int{1, 2, 3}, recA{1, 2}, strA{"s"}
	conv := func(name string, v any, to any) {
		add("ptr-convert-"+name, func() {
			c := reflect.ValueOf(v).Convert(reflect.TypeOf(to))
			fmt.Println(c.Type(), c.Elem().Interface(), c.Pointer() == reflect.ValueOf(v).Pointer())
		})
	}
	conv("int-to-defined", &n, (*integer)(nil))
	conv("array-to-unnamed", &a3, (*[3]int)(nil))
	conv("array-to-defined", &u3, (*arr)(nil))
	conv("array-to-sibling", &a3, (*sib)(nil))
	conv("struct", &ra, (*recB)(nil))
	conv("struct-with-string", &sa, (*strB)(nil))
	conv("defined-pointer", &n, ptrInt(nil))
	conv("same", &n, (*int)(nil))
	add("value-convert", func() {
		fmt.Println(reflect.ValueOf(n).Convert(reflect.TypeOf(integer(0))).Type(), reflect.ValueOf(a3).Convert(reflect.TypeOf(sib{})).Interface(), reflect.ValueOf(ra).Convert(reflect.TypeOf(recB{})).Interface())
	})
	add("names", func() {
		a, b := server{"a"}, server{"b"}
		fmt.Println(name(a.Name), name(b.Name), name(a.Name) == name(b.Name))
		fmt.Println(name(opener.Open), name(opener.Open) == name(opener.Open))
		f := a.Name
		fmt.Println(reflect.ValueOf(f).Pointer() == reflect.ValueOf(f).Pointer())
	})
	if len(os.Args) < 2 {
		for _, n := range order {
			fmt.Println(n)
		}
		return
	}
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered:", r)
		}
	}()
	if use() == 0 {
		cases[os.Args[1]]()
	}
}
