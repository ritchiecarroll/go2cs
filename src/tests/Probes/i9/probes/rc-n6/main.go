// One case per process: n6 <case>.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"sort"
	"sync"
)

type Namer interface{ Name() string }

type tag struct{ s string }

func (t tag) Name() string { return "tag " + t.s }

// embeds a plain interface, no methods of its own
type base[T any] struct {
	V T
	Namer
}

// embeds a plain interface and has a method of its own
type own[T any] struct {
	V T
	Namer
}

func (o own[T]) Get() T { return o.V }

// embeds error
type failure[T any] struct {
	error
	V T
}

// embeds fmt.Stringer
type shown[T any] struct {
	fmt.Stringer
	V T
}

type text string

func (t text) String() string { return "text " + string(t) }

// embeds a pointer to a struct with methods
type inner struct{ n int }

func (i *inner) Inc() int { i.n++; return i.n }

type holder[T any] struct {
	*inner
	V T
}

// a generic wrapper around sort.Interface, as sort.Reverse does without generics
type by[T any] struct {
	sort.Interface
	V T
}

// used in compiled code as the interface
type used[T any] struct {
	V T
	Namer
}

func call(n Namer) string { return n.Name() }

type plain struct{ n int }

func (p plain) Two() int   { return 2 * p.n }
func (p *plain) Inc() int  { p.n++; return p.n }

// the workaround: the embedded interface's method declared on the generic struct
type declared[T any] struct {
	Namer
	V T
}

func (d declared[T]) Name() string { return d.Namer.Name() }

// the other one: a named field
type field[T any] struct {
	N Namer
	V T
}

type cache[K comparable, V any] struct {
	sync.Mutex
	M map[K]V
}

type rw[T any] struct {
	*sync.RWMutex
	V T
}

type value[T any] struct {
	plain
	V T
}

type generic[T any] struct {
	list[T]
	W int
}

type list[T any] struct{ V []T }

func (l list[T]) Len() int { return len(l.V) }

type viaptr[T any] struct {
	*list[T]
	W int
}


type nosuch interface {
	Lock()
	Zzz()
}

type onlyZzz interface{ Zzz() }

func must(f func()) {
	defer func() { fmt.Println("recovered:", recover()) }()
	f()
}

func main() {
	b, o := base[int]{1, tag{"b"}}, own[int]{2, tag{"o"}}
	cases := map[string]func(){
		"println-base":     func() { fmt.Println(b.V, fmt.Sprint(b) != "") },
		"println-own":      func() { fmt.Println(fmt.Sprint(o) != "") },
		"assert-base":      func() { _, ok := any(b).(Namer); fmt.Println(ok) },
		"assert-own":       func() { n, ok := any(o).(Namer); fmt.Println(ok, n.Name()) },
		"assert-own-get":   func() { g, ok := any(o).(interface{ Get() int }); fmt.Println(ok, g.Get()) },
		"assert-miss":      func() { _, ok := any(o).(fmt.Stringer); fmt.Println(ok) },
		"typeswitch":       func() { switch v := any(b).(type) { case error: fmt.Println("error"); case Namer: fmt.Println(v.Name()) } },
		"static":           func() { var n Namer = used[int]{1, tag{"u"}}; fmt.Println(n.Name(), call(n)) },
		"static-assert":    func() { var n Namer = used[int]{1, tag{"u"}}; _, ok := any(n).(Namer); fmt.Println(ok) },
		"error-println":    func() { fmt.Println(failure[int]{errors.New("boom"), 1}) },
		"error-return":     func() { var err error = failure[int]{errors.New("boom"), 1}; fmt.Println(err) },
		"error-as":         func() { var err error = fmt.Errorf("w: %w", failure[int]{errors.New("boom"), 1}); var f failure[int]; fmt.Println(errors.As(err, &f), f.V) },
		"stringer-println": func() { fmt.Println(shown[int]{text("x"), 1}) },
		"json":             func() { r, err := json.Marshal(struct{ B own[int] }{own[int]{V: 3}}); fmt.Println(string(r), err) },
		"reflect-num":      func() { fmt.Println(reflect.TypeOf(o).NumMethod(), reflect.TypeOf(b).NumMethod()) },
		"reflect-call":     func() { fmt.Println(reflect.ValueOf(o).MethodByName("Name").Call(nil)[0]) },
		"pointer-println":  func() { fmt.Println(fmt.Sprint(&b) != "") },
		"holder-println":   func() { fmt.Println(fmt.Sprint(holder[int]{&inner{}, 1}) != "") },
		"sort":             func() { s := []int{3, 1, 2}; sort.Sort(by[int]{sort.IntSlice(s), 1}); fmt.Println(s) },
		"declared-println": func() { fmt.Println(fmt.Sprint(declared[int]{tag{"x"}, 1}) != "") },
		"declared-assert":  func() { n, ok := any(declared[int]{tag{"x"}, 1}).(Namer); fmt.Println(n.Name(), ok) },
		"field-println":    func() { fmt.Println(fmt.Sprint(field[int]{tag{"x"}, 1}) != "") },
		"mutex-println":    func() { fmt.Println(fmt.Sprint(&cache[string, int]{M: map[string]int{"a": 1}}) != "") },
		"mutex-json":       func() { b, err := json.Marshal(&cache[string, int]{M: map[string]int{"a": 1}}); fmt.Println(string(b), err) },
		"rwmutex-println":  func() { fmt.Println(fmt.Sprint(rw[int]{&sync.RWMutex{}, 1}) != "") },
		"value-println":    func() { fmt.Println(value[int]{plain{3}, 1}) },
		"value-pointer":    func() { fmt.Println(fmt.Sprint(&value[int]{plain{3}, 1}) != "") },
		"generic-println":  func() { fmt.Println(generic[int]{list[int]{[]int{1}}, 2}) },
		"viaptr-println":   func() { fmt.Println(fmt.Sprint(viaptr[int]{&list[int]{[]int{1}}, 2}) != "") },
		"locker-pointer":   func() { _, ok := any(&cache[string, int]{}).(sync.Locker); fmt.Println(ok) },
		"locker-static":    func() { var l sync.Locker = &cache[string, int]{}; l.Lock(); l.Unlock(); _, ok := any(l).(sync.Locker); fmt.Println(ok) },
		"locker-value":     func() { _, ok := any(value[int]{}).(sync.Locker); fmt.Println(ok) },
		"incer-value":      func() { _, ok := any(value[int]{}).(interface{ Inc() int }); fmt.Println(ok) },
		"incer-pointer":    func() { i, ok := any(&value[int]{}).(interface{ Inc() int }); fmt.Println(ok, i.Inc()) },
		"two-value":        func() { i, ok := any(value[int]{plain{2}, 1}).(interface{ Two() int }); fmt.Println(ok, i.Two()) },
		"half-missing":     func() { _, ok := any(&cache[string, int]{}).(nosuch); fmt.Println(ok) },
		"missing":          func() { _, ok := any(&cache[string, int]{}).(onlyZzz); fmt.Println(ok) },
		"half-text":        func() { must(func() { _ = any(&cache[string, int]{}).(nosuch) }) },
		"locker-switch":    func() { switch any(&cache[string, int]{}).(type) { case onlyZzz: fmt.Println("zzz"); case nosuch: fmt.Println("nosuch"); default: fmt.Println("default") } },
		"num-cache":        func() { fmt.Println(reflect.TypeOf(&cache[string, int]{}).NumMethod(), reflect.TypeOf(cache[string, int]{}).NumMethod()) },
		"byname-missing":   func() { fmt.Println(reflect.ValueOf(&cache[string, int]{}).MethodByName("Zzz").IsValid()) },
		"byname-own":       func() { fmt.Println(reflect.ValueOf(o).MethodByName("Get").Call(nil)[0]) },
		"implements":       func() { fmt.Println(reflect.TypeOf(&cache[string, int]{}).Implements(reflect.TypeFor[onlyZzz]())) },
		"implements-lock":  func() { fmt.Println(reflect.TypeOf(&cache[string, int]{}).Implements(reflect.TypeFor[sync.Locker]())) },
		"own-cache-get":    func() { g, ok := any(o).(interface{ Get() int }); _, no := any(o).(interface{ Get() string }); fmt.Println(ok, g.Get(), no) },
		"unmarshal":        func() { var c cache[string, int]; err := json.Unmarshal([]byte(`{"M":{"a":2}}`), &c); fmt.Println(c.M["a"], err) },
		"printf-verbs":     func() { fmt.Println(fmt.Sprintf("%+v", o) != "", fmt.Sprintf("%#v", b) != "") },
	}
	if len(os.Args) < 2 {
		names := []string{}
		for n := range cases {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			fmt.Println(n)
		}
		return
	}
	cases[os.Args[1]]()
}
