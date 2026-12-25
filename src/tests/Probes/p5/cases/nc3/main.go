package main

import (
	"fmt"
	"reflect"
	"sync"
)

type Arr struct{ A [2]<-chan int }
type Reg struct{ L []<-chan int }
type Tab struct{ M map[string]<-chan int }

func rn() any { return (<-chan int)(nil) }

func main() {
	var a Arr
	v := reflect.ValueOf(a).Field(0)
	fmt.Println("array field elem", v.Index(0).Interface() == rn())
	fmt.Println("array elem", reflect.ValueOf([2]<-chan int{}).Index(0).Interface() == rn())
	s := make([]<-chan int, 2)
	fmt.Println("slice elem", reflect.ValueOf(s).Index(0).Interface() == rn())
	fmt.Println("slice elem pair", reflect.ValueOf(s).Index(0).Interface() == reflect.ValueOf(s).Index(1).Interface())
	fmt.Println("slice elem direct", any(s[0]) == rn())
	s2 := []<-chan int{nil, nil}
	fmt.Println("slice lit elem", reflect.ValueOf(s2).Index(0).Interface() == rn())
	fmt.Println("mixed", reflect.ValueOf(s).Index(0).Interface() == reflect.ValueOf(s2).Index(0).Interface())
	r := Reg{L: make([]<-chan int, 1)}
	fmt.Println("struct slice elem", reflect.ValueOf(r).Field(0).Index(0).Interface() == rn())
	m := map[string]<-chan int{"a": nil}
	fmt.Println("map elem", reflect.ValueOf(m).MapIndex(reflect.ValueOf("a")).Interface() == rn())
	var u <-chan int
	m["b"] = u
	fmt.Println("map elem var", reflect.ValueOf(m).MapIndex(reflect.ValueOf("b")).Interface() == rn())
	t := Tab{M: map[string]<-chan int{"a": s[0]}}
	fmt.Println("struct map elem", reflect.ValueOf(t).Field(0).MapIndex(reflect.ValueOf("a")).Interface() == rn())
	it := reflect.ValueOf(map[string]<-chan int{"a": nil}).MapRange()
	it.Next()
	fmt.Println("map range", it.Value().Interface() == rn())
	ap := reflect.Append(reflect.ValueOf(s), reflect.Zero(reflect.TypeOf(u)))
	fmt.Println("append", ap.Index(2).Interface() == rn())
	ms := reflect.MakeSlice(reflect.TypeOf(s), 1, 1)
	fmt.Println("makeslice", ms.Index(0).Interface() == rn())
	fmt.Println("zero array", reflect.Zero(reflect.TypeOf(a.A)).Index(1).Interface() == rn())
	var sm sync.Map
	sm.Store(rn(), 1)
	_, ok := sm.Load(reflect.ValueOf(s).Index(0).Interface())
	fmt.Println("sync.Map", ok)
	seen := map[any]bool{rn(): true}
	fmt.Println("seen", seen[reflect.ValueOf(s).Index(1).Interface()], seen[any(s[1])], seen[any(a.A[0])])
	b := make(chan int)
	s[0] = b
	m["c"] = b
	a.A[1] = b
	fmt.Println("set slice elem", reflect.ValueOf(s).Index(0).Interface() == any((<-chan int)(b)))
	fmt.Println("set map elem", reflect.ValueOf(m).MapIndex(reflect.ValueOf("c")).Interface() == any((<-chan int)(b)))
	fmt.Println("set array elem", reflect.ValueOf(a.A).Index(1).Interface() == any((<-chan int)(b)))
	p := &s[1]
	fmt.Println("pointer", reflect.ValueOf(p).Elem().Interface() == rn(), any(*p) == rn())
}
