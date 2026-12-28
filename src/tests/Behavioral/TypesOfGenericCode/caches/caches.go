// Package caches: both types in one program, with encoding/json, encoding/gob and maps, in either order.
package caches

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"reflect"
	"sync"
)

type Any interface{}
type Named interface{ M() int }
type impl int

func (i impl) M() int { return int(i) }

type PA struct {
	L []any
	M map[string]any
	F any
}
type NA struct {
	L []Any
	M map[string]Any
	F Any
}
type Box[T any] struct {
	V T `json:"v"`
	W []T
}

func of[T any](v T) reflect.Type { return reflect.TypeOf(v) }
func js(v any) string {
	b, err := json.Marshal(v)
	return fmt.Sprint(string(b), " ", err)
}
func un[T any](s string) string {
	var v T
	err := json.Unmarshal([]byte(s), &v)
	return fmt.Sprintf("%T %v %v", v, v, err)
}
func gb[T any](v T) string {
	var b bytes.Buffer
	if err := gob.NewEncoder(&b).Encode(&v); err != nil {
		return "enc " + err.Error()
	}
	var w T
	err := gob.NewDecoder(&b).Decode(&w)
	return fmt.Sprintf("%T %v %v", w, w, err)
}
func gany(v any) string {
	var b bytes.Buffer
	h := struct{ X any }{v}
	if err := gob.NewEncoder(&b).Encode(&h); err != nil {
		return "enc " + err.Error()
	}
	var w struct{ X any }
	err := gob.NewDecoder(&b).Decode(&w)
	return fmt.Sprintf("%T %v %v", w.X, w.X, err)
}

func plain() {
	fmt.Println(js([]any{1, "a"}), js(PA{L: []any{1}, F: 2}), js(Box[any]{V: 1}), js(Box[[]any]{V: []any{1}}))
	fmt.Println(js([]chan int{nil}), js(map[string]chan int{"a": nil}), js(struct{ C []chan int }{[]chan int{nil}}))
	fmt.Println(un[[]any](`[1,"b"]`), un[[]any](`{"a":1}`), un[map[string]any](`[1]`), un[Box[[]any]](`{"v":3}`), un[[]chan int](`[1]`))
	fmt.Println(gb([]any{1, "x"}), gb(PA{L: []any{1}, M: map[string]any{"k": "v"}}))
	fmt.Println(gany([]any{1, 2}), gany([]chan int{}))
}
func named() {
	fmt.Println(js([]Any{1, "a"}), js(NA{L: []Any{1}, F: 2}), js(Box[Any]{V: 1}), js(Box[[]Any]{V: []Any{1}}))
	fmt.Println(js([]<-chan int{nil}), js(map[string]<-chan int{"a": nil}), js(struct{ C []<-chan int }{[]<-chan int{nil}}))
	var v []Any
	fmt.Println(json.Unmarshal([]byte(`{"a":1}`), &v))
	var m map[string]Any
	fmt.Println(json.Unmarshal([]byte(`[1]`), &m), json.Unmarshal([]byte(`{"q":[1]}`), &m), m)
	var b Box[[]Any]
	fmt.Println(json.Unmarshal([]byte(`{"v":[3]}`), &b), b)
	var c []<-chan int
	fmt.Println(json.Unmarshal([]byte(`[1]`), &c))
	fmt.Println(gb(NA{L: []Any{1}, M: map[string]Any{"k": "v"}}))
	fmt.Println(gany([]Any{1, 2}), gany([]<-chan int{}))
}
func maps(first, second reflect.Type) {
	m := map[reflect.Type]string{}
	m[first] = first.String()
	m[second] = second.String()
	var s sync.Map
	s.Store(second, second.String())
	s.Store(first, first.String())
	a, _ := s.Load(first)
	b, _ := s.Load(second)
	fmt.Println(len(m), m[first], m[second], a, b)
	delete(m, first)
	fmt.Println(len(m), m[second])
	x := map[any]int{first: 1}
	x[second]++
	fmt.Println(x[first] > 0, len(x))
}

// Run runs it.
func Run() {
	gob.Register([]any{})
	gob.Register([]Any{})
	gob.Register(impl(0))
	named()
	plain()
	named()
	// The other order, with types that the lines above do not use.
	fmt.Println(js([][]any{{1}}), js([][]Any{{1}}), js([][]chan int{{nil}}), js([][]<-chan int{{nil}}))
	fmt.Println(gb(struct{ X [][]any }{[][]any{{1}}}), gb(struct{ X [][]Any }{[][]Any{{"a"}}}))
	var u [][]any
	var w [][]Any
	fmt.Println(json.Unmarshal([]byte(`[3]`), &u), json.Unmarshal([]byte(`[3]`), &w))
	pc, nc, sc := reflect.TypeOf([]chan int{}), reflect.TypeOf([]<-chan int{}), reflect.TypeOf([]chan<- int{})
	pa, na := reflect.TypeOf([]any{}), reflect.TypeOf([]Any{})
	maps(pc, nc)
	maps(nc, pc)
	maps(nc, sc)
	maps(sc, nc)
	maps(pa, na)
	maps(na, pa)
	three := map[reflect.Type]string{nc: "recv", pc: "both", sc: "send"}
	fmt.Println(three[nc], three[pc], three[sc], len(three))
	fmt.Println(reflect.SliceOf(pc), reflect.SliceOf(nc), reflect.SliceOf(sc), reflect.SliceOf(pc))
	fmt.Println(reflect.PointerTo(na), reflect.PointerTo(pa), reflect.ArrayOf(2, nc), reflect.ArrayOf(2, pc), reflect.ChanOf(reflect.BothDir, na), reflect.ChanOf(reflect.BothDir, pa))
	fmt.Println(reflect.FuncOf([]reflect.Type{na}, []reflect.Type{pa}, false), reflect.FuncOf([]reflect.Type{pa}, []reflect.Type{na}, false))
	fmt.Println(reflect.DeepEqual([]Any{[]Any{1}}, []Any{[]Any{1}}), reflect.DeepEqual(NA{L: []Any{1}}, NA{L: []Any{1}}), reflect.DeepEqual([]<-chan int{nil}, []chan<- int{nil}))
	mm, ok := reflect.TypeFor[Named]().MethodByName("M")
	fmt.Println(mm.Name, ok, of(3) == reflect.TypeFor[int](), nc == sc)
}
