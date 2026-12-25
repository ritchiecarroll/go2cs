package main

import (
	"container/list"
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"time"
)

type Done <-chan struct{}
type Send chan<- int
type Both chan int
type W struct {
	Name string
	D    <-chan struct{}
	S    chan<- int
	B    chan int
	Q    Done
	E    Send
	F    Both
}
type Arr struct{ A [2]<-chan int }
type In struct {
	W
	P *W
	L []<-chan int
	M map[string]chan<- int
	I any
}
type Gen[T any] struct{ V T }
type K struct{ C <-chan int }

func chk(n string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(n, "panic", e)
		}
	}()
	fmt.Println(n, f())
}

func fields(n string, x any) {
	v := reflect.ValueOf(x)
	for i := 0; i < v.NumField(); i++ {
		f := v.Field(i)
		if !f.CanInterface() || f.Kind() != reflect.Chan {
			continue
		}
		i := i
		z := reflect.Zero(f.Type())
		chk(fmt.Sprintf("%s.%d", n, i), func() any {
			a, b := f.Interface(), z.Interface()
			m := map[any]int{b: 1}
			_, ok := m[a]
			return fmt.Sprint(a == b, ok, f.Equal(z), reflect.TypeOf(a) == f.Type(), fmt.Sprintf("%T", a), f.IsNil(), f.Comparable(), reflect.DeepEqual(a, b), f.Type().ChanDir())
		})
	}
}

func main() {
	var w W
	fields("var", w)
	fields("lit", W{Name: "a"})
	fields("ptr", reflect.New(reflect.TypeOf(w)).Elem().Interface())
	fields("zero", reflect.Zero(reflect.TypeOf(w)).Interface())
	b := make(chan int, 1)
	d := make(chan struct{})
	x := W{D: d, S: b, B: b, Q: d, E: b, F: b}
	fields("set", x)
	chk("set eq", func() any {
		v := reflect.ValueOf(x)
		return fmt.Sprint(v.Field(1).Interface() == any((<-chan struct{})(d)), v.Field(2).Interface() == any((chan<- int)(b)), v.Field(3).Interface() == any(b),
			v.Field(4).Interface() == any(Done(d)), v.Field(5).Interface() == any(Send(b)), v.Field(6).Interface() == any(Both(b)), v.Field(1).Interface() == any(d), v.Field(2).Interface() == any(b))
	})
	chk("nil eq", func() any {
		v := reflect.ValueOf(w)
		return fmt.Sprint(v.Field(1).Interface() == any((<-chan struct{})(nil)), v.Field(2).Interface() == any((chan<- int)(nil)), v.Field(3).Interface() == any((chan int)(nil)),
			v.Field(4).Interface() == any(Done(nil)), v.Field(5).Interface() == any(Send(nil)), v.Field(6).Interface() == any(Both(nil)), v.Field(2).Interface() == any((chan int)(nil)), v.Field(1).Interface() == nil)
	})
	chk("nil eq var", func() any {
		var r <-chan struct{}
		var s chan<- int
		return fmt.Sprint(reflect.ValueOf(&w).Elem().Field(1).Interface() == any(r), reflect.ValueOf(&w).Elem().Field(2).Interface() == any(s), any(w.D) == any(r), any(w.S) == any(s), any(w.D) == any(W{}.D))
	})
	chk("array", func() any {
		var a Arr
		v := reflect.ValueOf(a).Field(0)
		return fmt.Sprint(v.Index(0).Interface() == any((<-chan int)(nil)), v.Interface() == any([2]<-chan int{}), a == Arr{}, any(a) == any(Arr{}), reflect.DeepEqual(a, Arr{}))
	})
	chk("slice", func() any {
		s := make([]<-chan int, 2)
		v := reflect.ValueOf(s)
		return fmt.Sprint(v.Index(0).Interface() == any((<-chan int)(nil)), any(s[0]) == any((<-chan int)(nil)), reflect.DeepEqual(s, []<-chan int{nil, nil}))
	})
	chk("map", func() any {
		m := map[string]chan<- int{"a": nil}
		v := reflect.ValueOf(m).MapIndex(reflect.ValueOf("a"))
		return fmt.Sprint(v.Interface() == any((chan<- int)(nil)), any(m["a"]) == any((chan<- int)(nil)), any(m["b"]) == any(m["a"]), reflect.DeepEqual(m, map[string]chan<- int{"a": m["x"]}))
	})
	chk("nested", func() any {
		var p, q In
		p.P, q.P = &W{}, new(W)
		p.L, q.L = make([]<-chan int, 1), []<-chan int{nil}
		p.M, q.M = map[string]chan<- int{"a": nil}, map[string]chan<- int{"a": q.S}
		p.I, q.I = W{}, *new(W)
		return fmt.Sprint(reflect.DeepEqual(p, q), reflect.DeepEqual(&p, &q), p.W == q.W, p.I == q.I)
	})
	chk("iface dir", func() any {
		return fmt.Sprint(reflect.DeepEqual(any((<-chan int)(nil)), any((chan int)(nil))), reflect.DeepEqual([]any{(<-chan int)(b)}, []any{b}), reflect.DeepEqual([]any{(<-chan int)(b)}, []any{(<-chan int)(b)}))
	})
	chk("generic", func() any {
		var g Gen[<-chan int]
		var h Gen[Done]
		return fmt.Sprint(reflect.ValueOf(g).Field(0).Interface() == any((<-chan int)(nil)), reflect.ValueOf(h).Field(0).Interface() == any(Done(nil)), g == Gen[<-chan int]{}, reflect.DeepEqual(g, Gen[<-chan int]{}), reflect.DeepEqual(h, Gen[Done]{V: nil}))
	})
	chk("keys", func() any {
		m := map[K]int{{}: 1}
		var k K
		_, ok := m[k]
		_, ok2 := m[K{C: nil}]
		k2 := reflect.ValueOf(m).MapKeys()[0].Interface()
		am := map[any]int{K{}: 1}
		_, ok3 := am[k2]
		v := reflect.ValueOf(m).MapIndex(reflect.ValueOf(k))
		return fmt.Sprint(ok, ok2, ok3, k2 == any(k), v.IsValid())
	})
	chk("sync.Map", func() any {
		var m sync.Map
		m.Store(reflect.ValueOf(w).Field(1).Interface(), 1)
		_, ok := m.Load((<-chan struct{})(nil))
		_, ok2 := m.Load(w.D)
		_, ok3 := m.Load((chan struct{})(nil))
		return fmt.Sprint(ok, ok2, ok3)
	})
	chk("switch", func() any {
		s := ""
		v := reflect.ValueOf(w)
		for i := 1; i < v.NumField(); i++ {
			switch c := v.Field(i).Interface().(type) {
			case <-chan struct{}:
				s += fmt.Sprint("D", c == nil)
			case chan<- int:
				s += fmt.Sprint("S", c == nil)
			case chan int:
				s += fmt.Sprint("B", c == nil)
			case Done:
				s += fmt.Sprint("Q", c == nil)
			case Send:
				s += fmt.Sprint("E", c == nil)
			case Both:
				s += fmt.Sprint("F", c == nil)
			default:
				s += fmt.Sprintf("?%T", c)
			}
		}
		return s
	})
	chk("set through reflect", func() any {
		var a, c W
		reflect.ValueOf(&a).Elem().Field(1).Set(reflect.ValueOf(c).Field(1))
		reflect.ValueOf(&a).Elem().Field(2).Set(reflect.ValueOf(b))
		reflect.ValueOf(&a).Elem().Field(4).SetZero()
		c.S = b
		return fmt.Sprint(a == c, reflect.DeepEqual(a, c), reflect.ValueOf(a).Field(2).Interface() == any(c.S), reflect.ValueOf(a).Equal(reflect.ValueOf(c)))
	})
	chk("func", func() any {
		f := reflect.ValueOf(func(d <-chan struct{}, a any) (<-chan struct{}, bool) { return d, a == any(d) })
		o := f.Call([]reflect.Value{reflect.ValueOf(w).Field(1), reflect.ValueOf(w).Field(1)})
		return fmt.Sprint(o[0].Interface() == any((<-chan struct{})(nil)), o[1])
	})
	chk("elem", func() any {
		var r <-chan int
		v := reflect.ValueOf(&r).Elem()
		n := reflect.New(reflect.TypeOf(r)).Elem()
		cv := reflect.ValueOf(b).Convert(reflect.TypeOf(r))
		return fmt.Sprint(v.Interface() == any(r), n.Interface() == any(r), cv.Interface() == any((<-chan int)(b)), cv.Interface() == any(b), v.Equal(n))
	})
	chk("chan of chan", func() any {
		c := make(chan (<-chan int), 1)
		c <- nil
		v, _ := reflect.ValueOf(c).Recv()
		var z struct{ C <-chan (<-chan int) }
		return fmt.Sprint(v.Interface() == any((<-chan int)(nil)), reflect.ValueOf(z).Field(0).Interface() == any((<-chan (<-chan int))(nil)), reflect.DeepEqual(z, struct{ C <-chan (<-chan int) }{}))
	})
	chk("library", func() any {
		t := time.NewTimer(time.Hour)
		c, cancel := context.WithCancel(context.Background())
		cancel()
		v := reflect.ValueOf(t).Elem().Field(0)
		l := list.New()
		l.PushBack(v.Interface())
		return fmt.Sprint(v.Interface() == any(t.C), l.Front().Value == any(t.C), any(c.Done()) == any(c.Done()), any(context.Background().Done()) == any((<-chan struct{})(nil)), errors.Is(c.Err(), context.Canceled), reflect.DeepEqual(time.Timer{}, time.Timer{}))
	})
	chk("print", func() any { return fmt.Sprintf("%v %+v %#v", w, w, w) })
}
