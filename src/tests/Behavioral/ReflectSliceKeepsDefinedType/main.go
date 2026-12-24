// ReflectSliceKeepsDefinedType slices values of defined slice types through reflect. The result has the type of the
// sliced value, as `s[i:j]` has: `v.Slice(1, 3).Interface().(L)` holds and L's methods are there, also in a template's
// `slice`. A window of an array has the type []E. All windows share the elements.
package main

import (
	"fmt"
	"reflect"
	"strings"
	"text/template"
)

type L []int

func (l L) Sum() (s int) {
	for _, v := range l {
		s += v
	}
	return
}

type A [4]int
type B []byte
type Str string
type G[T any] []T
type N []L
type AA [][2]int

func (s Str) Up() string { return strings.ToUpper(string(s)) }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Print(name, ": ")
	f()
}

func main() {
	l := L{1, 2, 3, 4, 5}
	v := reflect.ValueOf(l)
	s := v.Slice(1, 3)
	fmt.Println(s.Type(), s.Len(), s.Cap(), s.Interface().(L).Sum(), s.Type() == v.Type(), s.NumMethod())
	s.Index(0).SetInt(20)
	t := v.Slice3(1, 2, 4)
	fmt.Println(t.Type(), t.Len(), t.Cap(), t.Interface(), l)
	t = reflect.Append(t, reflect.ValueOf(77))
	fmt.Println(t.Type(), t.Interface(), l)
	t = reflect.AppendSlice(t, s)
	fmt.Println(t.Type(), t.Interface(), l)
	fmt.Println(s.Slice(0, 4).Interface(), s.Slice(0, 4).Slice(1, 2).Type(), s.MethodByName("Sum").Call(nil)[0])
	a := A{1, 2, 3, 4}
	as := reflect.ValueOf(&a).Elem().Slice(1, 3)
	fmt.Println(as.Type(), as.Cap())
	as.Index(0).SetInt(9)
	fmt.Println(a, reflect.ValueOf(&a).Elem().Slice3(0, 1, 2).Type())
	fmt.Println(reflect.ValueOf(B("abc")).Slice(1, 2).Type(), string(reflect.ValueOf(B("abc")).Slice(1, 2).Bytes()))
	fmt.Println(reflect.ValueOf(Str("abc")).Slice(1, 2).Type(), reflect.ValueOf(Str("abc")).Slice(1, 2).Interface().(Str).Up())
	fmt.Println(reflect.ValueOf(G[string]{"a", "b"}).Slice(0, 1).Type(), reflect.ValueOf([]int{1, 2}).Slice(0, 1).Type())
	fmt.Println(reflect.ValueOf(N{{1}, {2}}).Slice(1, 2).Index(0).Interface().(L).Sum(), reflect.ValueOf(N{{1}, {2}}).Slice(1, 2).Type())
	aa := reflect.ValueOf(AA{{1, 2}, {3, 4}}).Slice(1, 2)
	fmt.Println(aa.Type(), aa.Type().Elem(), aa.Interface(), aa.Index(0).Len())
	fmt.Println(reflect.ValueOf(AA(nil)).Slice(0, 0).Type(), reflect.ValueOf(AA(nil)).Slice(0, 0).IsNil(), reflect.ValueOf(l).Slice(5, 5).IsNil(), reflect.ValueOf(L{}).Slice(0, 0).IsNil())
	var x struct{ F L }
	x.F = l
	f := reflect.ValueOf(&x).Elem().Field(0)
	f.Set(f.Slice(0, 2))
	fmt.Println(x, x.F.Sum())
	f.Set(f.Slice3(0, 1, 1))
	f.Set(reflect.Append(f, reflect.ValueOf(5)))
	fmt.Println(x, l)
	var i any = l
	e := reflect.ValueOf(&i).Elem().Elem().Slice(0, 1)
	fmt.Println(e.Type(), e.CanSet(), e.CanAddr())
	template.Must(template.New("").Parse("{{(slice . 1 3).Sum}} {{slice . 0 2}} {{printf \"%T\" (slice . 1 2 3)}}\n")).Execute(printer{}, l)
	try("bound", func() { v.Slice(2, 9) })
	try("bound3", func() { v.Slice3(2, 3, 9) })
	try("arr", func() { reflect.ValueOf(a).Slice(0, 1) })
	try("nil", func() {
		fmt.Println(reflect.ValueOf(L(nil)).Slice(0, 0).Type(), reflect.ValueOf(L(nil)).Slice3(0, 0, 0).IsNil())
	})
	w := reflect.New(v.Type()).Elem()
	w.Set(reflect.MakeSlice(v.Type(), 2, 5))
	w.Grow(9)
	fmt.Println(w.Type(), w.Slice(0, 7).Len(), w.Slice(0, 7).Type())
	sw := reflect.Swapper(s.Interface())
	sw(0, 1)
	fmt.Println(l, fmt.Sprintf("%T %v", s.Interface(), s))
}

type printer struct{}

func (printer) Write(p []byte) (int, error) { fmt.Print(string(p)); return len(p), nil }
