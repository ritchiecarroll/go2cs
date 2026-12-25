// ReflectMethodOffsets: reflect's method table read through rtype's nameOff, typeOff and textOff, each of which
// hands the runtime unsafe.Pointer(t) of its *rtype receiver: a method's name, its type and its code, through the
// Type and through a Value, on a value receiver, a pointer receiver and an interface.
package main

import (
	"fmt"
	"reflect"
	"runtime"
	"strconv"
)

type counter struct {
	name string
	n    int
}

func (c counter) Label(prefix string) string { return prefix + c.name + strconv.Itoa(c.n) }
func (c counter) Twice() int                 { return c.n * 2 }
func (c *counter) Bump(by int)               { c.n += by }

type labeler interface {
	Label(prefix string) string
}

func main() {
	c := &counter{name: "c", n: 3}

	for _, t := range []reflect.Type{reflect.TypeOf(*c), reflect.TypeOf(c), reflect.TypeOf((*labeler)(nil)).Elem()} {
		runtime.GC()
		fmt.Println(t, t.NumMethod())

		for i := 0; i < t.NumMethod(); i++ {
			m := t.Method(i)
			fmt.Println(" ", m.Name, m.Type, m.IsExported())
		}
	}

	v := reflect.ValueOf(c)
	runtime.GC()
	v.MethodByName("Bump").Call([]reflect.Value{reflect.ValueOf(4)})
	fmt.Println(v.MethodByName("Label").Call([]reflect.Value{reflect.ValueOf("x")})[0], c.n)
	fmt.Println(v.Elem().MethodByName("Twice").Call(nil)[0].Int())

	m, _ := reflect.TypeOf(c).MethodByName("Label")
	fmt.Println(m.Func.Call([]reflect.Value{v, reflect.ValueOf("f")})[0])

	var l labeler = *c
	fmt.Println(reflect.ValueOf(&l).Elem().Method(0).Call([]reflect.Value{reflect.ValueOf("i")})[0])

	// A method value's type, and a method value called as a func: reflect's methodReceiver.
	fmt.Println(v.MethodByName("Label").Type(), reflect.ValueOf(&l).Elem().Method(0).Type())
	f := v.MethodByName("Label").Interface().(func(string) string)
	runtime.GC()
	fmt.Println(f("y"))
	g := reflect.ValueOf(&l).Elem().Method(0).Interface().(func(string) string)
	fmt.Println(g("z"))
}
