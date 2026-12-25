package main

import (
	"fmt"
	"reflect"
	"sync"
)

type tables struct {
	List []<-chan int
	By   map[string]chan<- int
	Pair [2]<-chan int
}
type source struct{}

func (source) Done() <-chan int { return nil }

func noChannel() (<-chan int, error) { return nil, nil }

// A nil channel with a direction that reflect reads out of an element, a pointee or a func result: the managed type of the
// container does not name the direction, so the interface value takes any of the three for its own.
func nilElements() {
	recv, send := any((<-chan int)(nil)), any((chan<- int)(nil))
	list := make([]<-chan int, 2)
	by := map[string]chan<- int{"a": nil}
	keyed := map[<-chan int]string{nil: "none"}
	t := tables{List: list, By: by}

	show := func(name string, v reflect.Value, want any) {
		x := v.Interface()
		_, isRecv := x.(<-chan int)
		_, isSend := x.(chan<- int)
		seen := map[any]bool{want: true}
		var m sync.Map
		m.Store(want, name)
		_, loaded := m.Load(x)
		_, wantRecv := want.(<-chan int)
		fmt.Println(name, x == want, want == x, seen[x], loaded, isRecv == wantRecv || isSend == !wantRecv, v.IsNil())
	}

	show("slice", reflect.ValueOf(list).Index(0), recv)
	show("slice made by reflect", reflect.MakeSlice(reflect.TypeOf(list), 1, 1).Index(0), recv)
	show("array", reflect.ValueOf([2]<-chan int{}).Index(1), recv)
	show("array addressed", reflect.ValueOf(&t).Elem().Field(2).Index(0), recv)
	show("map", reflect.ValueOf(by).MapIndex(reflect.ValueOf("a")), send)
	show("map key", reflect.ValueOf(keyed).MapKeys()[0], recv)
	iter := reflect.ValueOf(by).MapRange()
	iter.Next()
	show("map range", iter.Value(), send)
	show("field, slice", reflect.ValueOf(t).Field(0).Index(1), recv)
	show("field, map", reflect.ValueOf(t).Field(1).MapIndex(reflect.ValueOf("a")), send)
	show("pointer to an element", reflect.ValueOf(&list[1]).Elem(), recv)
	show("result", reflect.ValueOf(source{}.Done).Call(nil)[0], recv)
	show("method result", reflect.ValueOf(source{}).MethodByName("Done").Call(nil)[0], recv)
	show("one of two results", reflect.ValueOf(noChannel).Call(nil)[0], recv)

	switch reflect.ValueOf(list).Index(0).Interface().(type) {
	case <-chan int:
		fmt.Println("switch: <-chan int")
	default:
		fmt.Println("switch: another")
	}

	// A channel that is there names its direction itself.
	c := make(chan int)
	list[0] = c
	x := reflect.ValueOf(list).Index(0).Interface()
	_, one := x.(<-chan int)
	_, two := x.(chan int)
	fmt.Println("set:", x == any((<-chan int)(c)), x == any(c), one, two)
	plain := reflect.ValueOf([]chan int{nil, c})
	fmt.Println("two-way:", plain.Index(0).Interface() == any((chan int)(nil)), plain.Index(1).Interface() == any(c), plain.Index(1).Interface() == any((<-chan int)(c)))
}
