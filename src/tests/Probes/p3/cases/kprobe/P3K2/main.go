package main

// Each shape the Known issues entry "reflect loses the direction of a channel inside a container" names. The entry
// says what the converted program prints for each; Go's output is the other column.

import (
	"fmt"
	"reflect"
)

type holder struct{ R <-chan int }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name+":", f())
}

func take(c <-chan int) int { return cap(c) }

func main() {
	ch := make(chan int, 1)
	var recv <-chan int = ch
	bidi := reflect.TypeOf(ch)

	try("value", func() any { return reflect.TypeOf(recv) })
	try("map type", func() any { return reflect.TypeOf(map[string]<-chan int{}) })
	try("slice type", func() any { return reflect.TypeOf([]<-chan int{}) })
	try("array type", func() any { return reflect.TypeOf([1]<-chan int{}) })
	try("types equal", func() any {
		return fmt.Sprint(reflect.TypeOf(map[string]<-chan int{}) == reflect.TypeOf(map[string]chan int{}),
			reflect.TypeOf([]<-chan int{}) == reflect.TypeOf([]chan int{}),
			reflect.TypeOf([1]<-chan int{}) == reflect.TypeOf([1]chan int{}))
	})

	m := map[string]<-chan int{"a": recv}
	s := []<-chan int{recv}
	a := [1]<-chan int{recv}
	cc := make(chan (<-chan int), 4)
	f := func() <-chan int { return recv }
	g := take

	try("read map element", func() any { return reflect.ValueOf(m).MapIndex(reflect.ValueOf("a")).Type() })
	try("read slice element", func() any { return reflect.ValueOf(s).Index(0).Type() })
	try("read array element", func() any { return reflect.ValueOf(a).Index(0).Type() })
	try("read received", func() any {
		cc <- recv
		x, _ := reflect.ValueOf(cc).Recv()
		return x.Type()
	})
	try("read result", func() any { return reflect.ValueOf(f).Call(nil)[0].Type() })

	e := reflect.ValueOf(m).MapIndex(reflect.ValueOf("a"))
	try("CanConvert", func() any { return e.CanConvert(bidi) })
	try("ConvertibleTo", func() any { return e.Type().ConvertibleTo(bidi) })
	try("AssignableTo", func() any { return e.Type().AssignableTo(bidi) })
	try("Convert then send", func() any {
		e.Convert(bidi).Interface().(chan int) <- 5
		return fmt.Sprint("sent ", <-ch)
	})

	rv := reflect.ValueOf(recv)
	try("SetMapIndex", func() any {
		reflect.ValueOf(m).SetMapIndex(reflect.ValueOf("b"), rv)
		return len(m)
	})
	try("Append", func() any { return reflect.Append(reflect.ValueOf(s), rv).Len() })
	try("Index Set", func() any { reflect.ValueOf(s).Index(0).Set(rv); return "set" })
	try("Send", func() any { reflect.ValueOf(cc).Send(rv); return len(cc) })
	try("Call", func() any { return reflect.ValueOf(g).Call([]reflect.Value{rv})[0].Int() })

	// "A struct field, and a variable set through a pointer to it, answer as in Go."
	hv := holder{recv}
	try("struct field", func() any {
		fv := reflect.ValueOf(&hv).Elem().Field(0)
		fv.Set(rv)
		return fmt.Sprint(fv.Type(), fv.CanConvert(bidi), fv.Type().AssignableTo(bidi))
	})
	try("variable through pointer", func() any {
		var r2 <-chan int
		pv := reflect.ValueOf(&r2).Elem()
		pv.Set(rv)
		return fmt.Sprint(pv.Type(), pv.CanConvert(bidi), r2 == recv)
	})

	// The reading workaround: ask the value again.
	try("workaround type", func() any { return reflect.ValueOf(e.Interface()).Type() })
	try("workaround CanConvert", func() any { return reflect.ValueOf(e.Interface()).CanConvert(bidi) })
	try("workaround Convert", func() any { return reflect.ValueOf(e.Interface()).Convert(bidi).Type() })

	// The writing workaround: store in Go code, or call the func directly.
	try("workaround store", func() any {
		m["c"] = recv
		s = append(s, recv)
		return fmt.Sprint(len(m), len(s), take(recv), reflect.TypeOf(m["c"]), reflect.TypeOf(s[1]))
	})
}
