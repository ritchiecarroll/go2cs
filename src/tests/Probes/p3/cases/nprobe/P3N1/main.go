// Review probe: reflect.NewAt with a nil pointer reached several ways, what the nil result answers, and pointers that
// are not nil and must still name their storage (zero-size values among them).
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type Q struct {
	N    int
	Name string
}

func (q *Q) Label() string {
	if q == nil {
		return "nil Q"
	}
	return "Q " + q.Name
}

type holder struct {
	p *Q
	u unsafe.Pointer
}

type empty struct{}

func none() unsafe.Pointer { return nil }

func show(tag string, v reflect.Value) {
	fmt.Println(tag, v.Kind(), v.Type(), v.IsNil(), v.IsZero(), v.IsValid(), v.Elem().IsValid(), v.Pointer() == 0, v.CanSet(), v.Interface() == nil)
}

func nils() {
	t := reflect.TypeOf(Q{})
	var up unsafe.Pointer
	var q *Q
	var h holder
	hp := &holder{}
	show("01", reflect.NewAt(t, nil))
	show("02", reflect.NewAt(t, up))
	show("03", reflect.NewAt(t, unsafe.Pointer(q)))
	show("04", reflect.NewAt(t, unsafe.Pointer(uintptr(0))))
	show("05", reflect.NewAt(t, unsafe.Pointer(h.p)))
	show("06", reflect.NewAt(t, h.u))
	show("07", reflect.NewAt(t, hp.u))
	show("08", reflect.NewAt(t, none()))
	show("09", reflect.NewAt(t, unsafe.Pointer(reflect.ValueOf(q).Pointer())))
	show("10", reflect.NewAt(t, reflect.ValueOf(q).UnsafePointer()))
	show("11", reflect.NewAt(t, unsafe.Add(up, 0)))
}

func answers() {
	v := reflect.NewAt(reflect.TypeOf(Q{}), nil)
	face := v.Interface()
	typed, ok := face.(*Q)
	labeled, isLabeled := face.(interface{ Label() string })
	fmt.Printf("12 %v %T %v %v %v %v\n", face, face, typed == nil, ok, isLabeled, face != nil)
	fmt.Println("13", typed.Label(), labeled.Label(), v.NumMethod(), v.MethodByName("Label").Call(nil)[0])
	clone := reflect.New(v.Type()).Elem()
	clone.Set(v)
	fmt.Println("14", clone.IsNil(), clone.Type(), reflect.DeepEqual(face, (*Q)(nil)), reflect.DeepEqual(face, &Q{}), v.Equal(reflect.ValueOf((*Q)(nil))))
	func() {
		defer func() { fmt.Println("15", recover() != nil) }()
		v.Elem().Field(0).SetInt(1)
	}()
	func() {
		defer func() { fmt.Println("16", recover() != nil) }()
		fmt.Println(typed.N)
	}()
}

func kinds() {
	var err error
	types := []reflect.Type{
		reflect.TypeOf(0), reflect.TypeOf(""), reflect.TypeOf([2]int{}), reflect.TypeOf([]int{}), reflect.TypeOf(map[string]int{}),
		reflect.TypeOf(&Q{}), reflect.TypeOf(func() {}), reflect.TypeOf(make(chan int)), reflect.TypeOf(&err).Elem(), reflect.TypeOf(empty{}),
		reflect.TypeOf([0]int{}), reflect.TypeOf(unsafe.Pointer(nil)), reflect.TypeOf(struct{ A [2]Q }{}),
	}
	for i, t := range types {
		v := reflect.NewAt(t, nil)
		fmt.Println("17", i, v.Type(), v.IsNil(), v.Type().Elem() == t, v.Kind())
	}
}

func live() {
	q := Q{N: 1, Name: "one"}
	v := reflect.NewAt(reflect.TypeOf(q), unsafe.Pointer(&q))
	v.Elem().Field(0).SetInt(7)
	fmt.Println("18", v.IsNil(), q.N, v.Interface().(*Q) == &q, v.Interface().(*Q).Label())
	n := 5
	w := reflect.NewAt(reflect.TypeOf(0), unsafe.Pointer(&n))
	w.Elem().SetInt(9)
	fmt.Println("19", w.IsNil(), n)
	arr := [3]int{1, 2, 3}
	e := reflect.NewAt(reflect.TypeOf(0), unsafe.Pointer(&arr[1]))
	e.Elem().SetInt(20)
	fmt.Println("20", e.IsNil(), arr)
	name := reflect.NewAt(reflect.TypeOf(""), unsafe.Pointer(&q.Name))
	name.Elem().SetString("two")
	fmt.Println("21", name.IsNil(), q.Name)
	var z empty
	ze := reflect.NewAt(reflect.TypeOf(z), unsafe.Pointer(&z))
	fmt.Println("22", ze.IsNil(), ze.Elem().IsValid(), ze.Type(), ze.Elem().NumField())
	var za [0]int
	zv := reflect.NewAt(reflect.TypeOf(za), unsafe.Pointer(&za))
	fmt.Println("23", zv.IsNil(), zv.Elem().Len(), zv.Type())
	some := make([]int, 0)
	sd := reflect.NewAt(reflect.TypeOf(0), unsafe.Pointer(unsafe.SliceData(some)))
	var nilSlice []int
	nd := reflect.NewAt(reflect.TypeOf(0), unsafe.Pointer(unsafe.SliceData(nilSlice)))
	fmt.Println("24", sd.IsNil(), nd.IsNil())
	hp := &holder{p: &q}
	inner := reflect.NewAt(reflect.TypeOf(q), unsafe.Pointer(hp.p))
	fmt.Println("25", inner.IsNil(), inner.Elem().Field(1))
	zs := new(empty)
	zp := reflect.NewAt(reflect.TypeOf(empty{}), unsafe.Pointer(zs))
	zf := struct {
		a int
		e empty
	}{}
	zfe := reflect.NewAt(reflect.TypeOf(empty{}), unsafe.Pointer(&zf.e))
	fmt.Println("26", zp.IsNil(), zfe.IsNil(), zp.Elem().IsValid())
}

func main() {
	nils()
	answers()
	kinds()
	live()
}
