package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

type Any interface{}
// Else is a second name for the same type.
type Else interface{}
type SR []<-chan int
type MS map[string]chan<- int
type MK map[<-chan int]Any
type AR [2]<-chan int
type FR func(<-chan int) chan<- int
type FA func([]Any) []<-chan int
type PR *[]<-chan int
type CR <-chan []<-chan int
type CA chan Any
type SA []Any
type MA map[string]Any
type AA [2]Any
type PA *[]Any
type SA2 SA
type SS struct {
	A []<-chan int
	B SR
	F FR
	N struct{ Q []Any }
}

func rel(n string, a, b reflect.Type) {
	fmt.Println(n, a, b, a.AssignableTo(b), b.AssignableTo(a), a.ConvertibleTo(b), a == b)
}

func defined() {
	c := make(chan int, 1)
	for _, x := range []any{SR{}, MS{}, MK{}, AR{}, CR(nil), CA(nil), SA{}, MA{}, AA{}, SA2{}, []SR{}, map[string]SA{}} {
		t := reflect.TypeOf(x)
		fmt.Println(t, t.Kind(), t.Elem(), t.Elem().Kind())
		if t.Kind() == reflect.Map {
			fmt.Println(" key", t.Key())
		}
	}
	for _, x := range []any{FR(nil), FA(nil), func(<-chan int) chan<- int { return nil }, func([]Any) []<-chan int { return nil }} {
		t := reflect.TypeOf(x)
		fmt.Println(t, t.In(0), t.Out(0))
	}
	fmt.Println(reflect.TypeOf(PR(nil)), reflect.TypeOf(PR(nil)).Elem(), reflect.TypeOf(PA(nil)).Elem())
	rel("sr", reflect.TypeOf([]<-chan int{}), reflect.TypeOf(SR{}))
	rel("sr2", reflect.TypeOf([]chan<- int{}), reflect.TypeOf(SR{}))
	rel("ms", reflect.TypeOf(map[string]chan<- int{}), reflect.TypeOf(MS{}))
	rel("ar", reflect.TypeOf([2]<-chan int{}), reflect.TypeOf(AR{}))
	rel("fr", reflect.TypeOf(func(<-chan int) chan<- int { return nil }), reflect.TypeOf(FR(nil)))
	rel("fr2", reflect.TypeOf(func(chan<- int) chan<- int { return nil }), reflect.TypeOf(FR(nil)))
	rel("fa", reflect.TypeOf(func([]Any) []<-chan int { return nil }), reflect.TypeOf(FA(nil)))
	rel("sa", reflect.TypeOf([]Any{}), reflect.TypeOf(SA{}))
	rel("sa2", reflect.TypeOf([]Else{}), reflect.TypeOf(SA{}))
	rel("sa3", reflect.TypeOf(SA{}), reflect.TypeOf(SA2{}))
	rel("ma", reflect.TypeOf(map[string]Any{}), reflect.TypeOf(MA{}))
	rel("cr", reflect.TypeOf((<-chan []<-chan int)(nil)), reflect.TypeOf(CR(nil)))
	sa := SA{1, "x"}
	v := reflect.ValueOf(sa)
	fmt.Println(v.Index(0).Type(), v.Index(0).Kind(), v.Index(0).Elem().Kind(), reflect.Append(v, reflect.ValueOf(2.5)))
	ms := reflect.MakeSlice(reflect.TypeOf(sa), 2, 4)
	ms.Index(0).Set(reflect.ValueOf(9))
	fmt.Println(ms, ms.Type(), ms.Interface().(SA)[0], ms.Slice(0, 1).Type())
	mm := reflect.MakeMap(reflect.TypeOf(MA{}))
	mm.SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf(3))
	fmt.Println(mm, mm.MapIndex(reflect.ValueOf("k")).Type(), mm.Interface().(MA)["k"])
	sr := SR{c, nil}
	c <- 4
	fmt.Println(reflect.ValueOf(sr).Index(0).Type(), reflect.ValueOf(sr).Index(1).Type())
	x, ok := reflect.ValueOf(sr).Index(0).Recv()
	fmt.Println(x, ok)
	sv := reflect.ValueOf([]<-chan int(sr))
	fmt.Println(sv.Convert(reflect.TypeOf(SR{})).Type(), reflect.ValueOf(sr).Convert(sv.Type()).Type(), len(sv.Convert(reflect.TypeOf(SR{})).Interface().(SR)))
	var h SS
	hv := reflect.ValueOf(&h).Elem()
	hv.Field(0).Set(reflect.ValueOf(sr))
	hv.Field(1).Set(sv)
	hv.Field(2).Set(reflect.ValueOf(func(<-chan int) chan<- int { return c }))
	fmt.Println(len(h.A), len(h.B), h.F(nil) == c, hv.Field(3).Type(), hv.Type().Field(3).Type.Field(0).Type)
	b, err := json.Marshal(map[string]any{"a": sa, "b": MA{"q": SA{nil}}, "c": AA{1, 2}})
	fmt.Println(string(b), err)
	var back SA
	fmt.Println(json.Unmarshal([]byte(`[1,[2],{"z":null}]`), &back), back)
	var bm MA
	fmt.Println(json.Unmarshal([]byte(`{"a":[2],"b":{"z":null}}`), &bm), bm)
	fmt.Println(reflect.DeepEqual(sa, SA{1, "x"}), reflect.DeepEqual(sa, []Any(sa)), any(AA{1, 2}) == any(AA{1, 2}))
	fmt.Printf("%v %#v %T\n", sa, MA{"a": 1}, []Any(sa))
	out := reflect.ValueOf(h.F).Call([]reflect.Value{reflect.ValueOf((<-chan int)(c))})
	fmt.Println(out[0].Type())
	ca := make(CA, 1)
	ca <- "in"
	_, got, _ := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(ca)}})
	fmt.Println(got.Type(), got.Elem())
	ar := AR{c, nil}
	part := reflect.ValueOf(&ar).Elem().Slice(0, 1)
	fmt.Println(part.Type(), part.Len(), part.Index(0).Type(), reflect.ValueOf(sr).Slice(1, 2).Type())
	grown := reflect.ValueOf(&sr).Elem()
	grown.Grow(8)
	grown.SetLen(3)
	fmt.Println(grown.Index(2).IsNil(), grown.Index(2).Type(), len(sr))
}
