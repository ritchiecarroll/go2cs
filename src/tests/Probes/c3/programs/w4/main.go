package main

import (
	"fmt"
	"reflect"
)

type S struct {
	A [2]int
	B []int
	P *int
	N struct{ X [2]string }
	M map[string][2]int
}
type I interface{ M() }
type X struct{ a [2]int }

func (x X) M()   { x.a[0]++ }
func (x *X) PM() { x.a[0]++ }

func main() {
	n := 1
	s := S{A: [2]int{1, 2}, B: []int{1}, P: &n, M: map[string][2]int{"k": {1, 2}}}
	v := reflect.ValueOf(s)
	c := v.Interface().(S)
	c.A[0] = 9
	fmt.Println("01", s.A, c.A, v.Field(0).Index(1).Int())
	pv := reflect.ValueOf(&s).Elem()
	pv.Field(0).Index(0).SetInt(50)
	a := pv.Field(0).Interface().([2]int)
	a[1] = 60
	fmt.Println("02", s.A, a)
	p := pv.Field(0).Addr().Interface().(*[2]int)
	p[1] = 70
	fmt.Println("03", s.A, p == &s.A)
	pv.Field(0).Set(reflect.ValueOf([2]int{3, 4}))
	fmt.Println("04", s.A, *p)
	x := [2]int{5, 6}
	pv.Field(0).Set(reflect.ValueOf(x))
	x[0] = 0
	fmt.Println("05", s.A, x)
	nv := reflect.New(reflect.TypeOf(s)).Elem()
	nv.Set(pv)
	nv.Field(0).Index(0).SetInt(1000)
	fmt.Println("06", s.A, nv.Field(0))
	mv := pv.FieldByName("M")
	e := mv.MapIndex(reflect.ValueOf("k")).Interface().([2]int)
	e[0] = 7
	mv.SetMapIndex(reflect.ValueOf("j"), reflect.ValueOf(e))
	e[0] = 8
	fmt.Println("07", s.M)
	sl := reflect.ValueOf([][2]int{{1, 2}, {3, 4}})
	sl.Index(0).Index(0).SetInt(100)
	el := sl.Index(1).Interface().([2]int)
	el[0] = 0
	fmt.Println("08", sl.Interface(), el)
	sl = reflect.Append(sl, reflect.ValueOf(x))
	x[1] = 0
	fmt.Println("09", sl.Interface(), sl.Len())
	fmt.Println("10", reflect.DeepEqual([2]int{1}, [2]int{1}), reflect.DeepEqual([]int(nil), []int{}), reflect.DeepEqual(s, s), reflect.DeepEqual(map[int][2]int{1: {}}, map[int][2]int{1: {}}))
	f := reflect.ValueOf(func(a [2]int) [2]int { a[0]++; return a })
	arg := [2]int{1, 1}
	r := f.Call([]reflect.Value{reflect.ValueOf(arg)})[0].Interface()
	fmt.Println("11", arg, r)
	xx := X{}
	var i I = xx
	i.M()
	xx.M()
	xx.PM()
	fmt.Println("12", i, xx)
	z := reflect.Zero(reflect.TypeOf(s)).Interface().(S)
	z.A[1] = 1
	fmt.Println("13", z.A, len(z.N.X), reflect.Zero(reflect.TypeOf([3]int{})).Len())
	ch := make(chan [2]int, 1)
	cv := reflect.ValueOf(ch)
	cv.Send(reflect.ValueOf(arg))
	arg[0] = 9
	g, ok := cv.Recv()
	fmt.Println("14", g, ok)
	any1 := any(arg)
	av := reflect.ValueOf(&any1).Elem()
	arg[0] = 10
	fmt.Println("15", av.Elem().Index(0), av.Elem().CanSet(), reflect.TypeOf(arg), reflect.TypeOf(s).Field(3).Type)
	sw := reflect.Swapper([]int{1, 2})
	sw(0, 1)
	src := [][2]int{{1}, {2}, {3}}
	dst := make([][2]int, 2)
	fmt.Println("16", reflect.Copy(reflect.ValueOf(dst), reflect.ValueOf(src)))
	src[0][0] = 99
	fmt.Println("17", dst, src)
	it := reflect.ValueOf(map[[2]int]string{{1, 2}: "a"}).MapRange()
	for it.Next() {
		k := it.Key().Interface().([2]int)
		k[0] = 5
		fmt.Println("18", it.Key(), k, it.Value())
	}
	pn := pv.FieldByName("P")
	pn.Elem().SetInt(33)
	fmt.Println("19", n, pn.Interface().(*int) == &n, pn.Pointer() == reflect.ValueOf(&n).Pointer())
	bv := reflect.ValueOf(&s.B).Elem()
	bv.Set(reflect.Append(bv, reflect.ValueOf(2)))
	bv.Index(0).SetInt(44)
	sub := bv.Slice(1, 2)
	sub.Index(0).SetInt(45)
	fmt.Println("20", s.B)
	cmp := reflect.ValueOf(arg).Equal(reflect.ValueOf([2]int{10, 1}))
	fmt.Println("21", cmp, reflect.ValueOf(arg).Comparable(), reflect.TypeOf([2][]int{}).Comparable())
	conv := reflect.ValueOf([]int{1, 2, 3}).Convert(reflect.TypeOf([2]int{})).Interface().([2]int)
	conv[0] = 5
	fmt.Println("22", conv)
}
