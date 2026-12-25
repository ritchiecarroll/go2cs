package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type inner struct{ K [2]string }
type deep struct {
	A [2]inner
	S []int
	M map[string]int
}
type E interface{ Err() string }
type e1 [2]int

func (e e1) Err() string { return fmt.Sprint([2]int(e)) }

type node struct {
	next *node
	v    [1]int
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Print(name, ": ")
	f()
}

func cp(d, s any) int { return reflect.Copy(reflect.ValueOf(d), reflect.ValueOf(s)) }

func main() {
	try("deep", func() {
		s := []deep{{A: [2]inner{{[2]string{"a", "b"}}, {}}, S: []int{1}, M: map[string]int{"x": 1}}}
		d := make([]deep, 2)
		n := cp(d, s)
		s[0].A[0].K[1] = "z"
		s[0].S[0] = 7
		s[0].M["x"] = 8
		fmt.Println(n, d, s)
	})
	try("iface", func() {
		s := []E{e1{1, 2}, nil}
		d := make([]E, 2)
		cp(d, s)
		s[0] = e1{5, 6}
		fmt.Println(d[0].Err(), d[1])
	})
	try("mismatch", func() { cp(make([][2]int, 1), [][3]int{{1, 2, 3}}) })
	try("mismatch2", func() { cp([]int32{1}, []rune{2}); fmt.Println("same type") })
	try("mismatch3", func() { cp([]int{1}, []uint{2}) })
	try("named elem", func() { cp([]e1{{}}, [][2]int{{1, 2}}) })
	try("unaddr", func() { reflect.Copy(reflect.ValueOf([2]int{}), reflect.ValueOf([]int{1})) })
	try("nil", func() { fmt.Println(cp([]int(nil), []int{1}), cp([]int{1}, []int(nil)), cp([][2]int(nil), [][2]int{{}})) })
	try("bytes", func() {
		b := make([]byte, 5)
		fmt.Println(cp(b, []byte("abcdefg")), string(b))
		fmt.Println(cp(b[2:], b), string(b))
		fmt.Println(cp(b, "xy"), string(b))
	})
	try("window", func() {
		b := [6][2]int{{1}, {2}, {3}, {4}, {5}, {6}}
		w := b[2:4:4]
		cp(w, b[:])
		b[0][0] = 100
		fmt.Println(b, w)
		cp(b[1:], b[:5])
		fmt.Println(b)
	})
	try("unsafe", func() {
		b := [4]int{1, 2, 3, 4}
		w := unsafe.Slice(&b[1], 2)
		cp(w, []int{8, 9, 10})
		fmt.Println(b)
	})
	try("ptr elem", func() {
		s := []node{{v: [1]int{1}}, {v: [1]int{2}}}
		s[0].next = &s[1]
		d := make([]node, 2)
		p := &d[0]
		cp(d, s)
		s[0].v[0] = 9
		s[1].v[0] = 8
		p.v[0]++
		fmt.Println(d[0].v, d[0].next.v, d[1].v, p.v)
	})
	try("field array", func() {
		type T struct {
			A [2][2]int
			S [][2]int
		}
		x := T{S: [][2]int{{1, 2}, {3, 4}}}
		v := reflect.ValueOf(&x).Elem()
		fmt.Println(reflect.Copy(v.Field(0), v.Field(1)))
		x.S[0][0] = 9
		fmt.Println(x)
		fmt.Println(reflect.Copy(v.Field(1), v.Field(0)))
		x.A[1][1] = 7
		fmt.Println(x)
	})
	try("makeslice", func() {
		t := reflect.TypeOf([][2]int{})
		d := reflect.MakeSlice(t, 2, 4)
		s := [][2]int{{1, 2}, {3, 4}, {5, 6}}
		reflect.Copy(d, reflect.ValueOf(s))
		d = reflect.AppendSlice(d, reflect.ValueOf(s[2:]))
		s[2][1], s[0][0] = 0, 0
		fmt.Println(d.Interface(), d.Len(), d.Cap(), d.Slice(0, 4))
	})
	try("appendnil", func() {
		s := [][2]int{{1, 2}}
		var z [][2]int
		r := reflect.AppendSlice(reflect.ValueOf(z), reflect.ValueOf(s)).Interface().([][2]int)
		s[0][0] = 9
		fmt.Println(r, reflect.AppendSlice(reflect.ValueOf(s), reflect.ValueOf(z)))
	})
	try("big", func() {
		b := make([]int64, 1<<20)
		for i := range b {
			b[i] = int64(i)
		}
		cp(b[1:], b)
		sum := int64(0)
		for _, v := range b {
			sum += v
		}
		fmt.Println(sum)
	})
	try("strings", func() {
		s := []string{"a", "b", "c"}
		cp(s[1:], s)
		fmt.Println(s)
	})
	try("funcs", func() {
		s := []func() int{func() int { return 1 }, nil}
		d := make([]func() int, 2)
		cp(d, s)
		fmt.Println(d[0](), d[1] == nil)
	})
}
