// A Go type may be called System or Microsoft, as the namespaces at the root of the framework are. The converted code
// and what go2cs-gen writes for it name the type, and the framework's types beside it: the delegate of every func type,
// a caught exception, the span of a variadic parameter.
package main

import (
	"errors"
	"fmt"
	"reflect"
	"sort"
	"time"

	"TypeNamedSystem/alias"
	"TypeNamedSystem/api"
	"TypeNamedSystem/dotted"
	"TypeNamedSystem/sys"
)

// This package has one too, a generic one, and a type named like the other namespace.
type System[T any] struct{ value T }

func (s System[T]) Map(f func(T) T) System[T] { return System[T]{f(s.value)} }
func (s System[T]) Get() T                    { return s.value }

type Microsoft struct{ year int }

func (m Microsoft) Close() error           { return fmt.Errorf("closed %d", m.year) }
func (m *Microsoft) Name() string          { return fmt.Sprint("microsoft ", m.year) }
func (m Microsoft) Do(f func(int) int) int { return f(m.year) }

type getter[T any] interface{ Get() T }

type byName []sys.System

func (b byName) Len() int           { return len(b) }
func (b byName) Less(i, j int) bool { return b[i].Name() < b[j].Name() }
func (b byName) Swap(i, j int)      { b[i], b[j] = b[j], b[i] }

func main() {
	s := sys.New("unix")
	_, err := sys.FS(s).Open("x")
	fmt.Println(s.Close(), err, sys.Wrap(s).Close(), sys.WrapPointer(s).Name())

	var m sys.System = &Microsoft{2026}
	list := byName{sys.New("b"), m, sys.Named("a")}
	sort.Sort(list)

	for _, each := range list {
		fmt.Printf("%T %s %v\n", each, each.Name(), each.Close())
	}

	pool := sys.Pool[sys.System]{}
	pool.Add(m)
	pool.Add(sys.Named("z"))
	named := &sys.Pool[sys.Named]{}
	named.Add("n")
	fmt.Println(pool.Names(), named.Names())

	c := api.NewClient(7)
	fmt.Println(c.System().GC(), c.System().GC(), c.System(), *c.System())
	fmt.Println(c.Watch(func(n int) error { return fmt.Errorf("e%d", n) }, func(n int) { fmt.Println("opt", n) }))
	fmt.Println(c.Watch(func(int) error { panic(errors.New("boom")) }))
	fmt.Println(c.Hook("double", func(n int) int { return 2 * n })())
	fmt.Println((<-c.Later(func() string { return "later" }))())
	api.System{Name: "each"}.Each(func(n string) bool { fmt.Println(n); return true })()

	watch, gc := c.Watch, (*api.System).GC
	fmt.Println(watch(func(n int) error { return nil }), gc(c.System()))
	defer c.Watch(func(n int) error { fmt.Println("deferred", n); return nil })

	d := api.Derived(api.System{Name: "derived"})
	e := api.Embeds{System: c.System(), Extra: func() (int, error) { return 3, errors.New("extra") }}
	n, err := e.Extra()
	fmt.Println(d.Name, e.GC(), e.Name, n, err)
	op := api.Op(func(s api.System) api.System { s.Name += "!"; return s })
	fmt.Println(op.Apply(*c.System()), api.Grid{{Name: "g"}}, api.List{{Name: "l"}}, api.Table{"k": {Name: "t"}})
	fmt.Println(api.NewRunner("r").Run(func(n int) int { return n + 1 }, func() { fmt.Println("ran") })())

	g := System[string]{"v"}
	var get getter[string] = g.Map(func(s string) string { return s + s })
	fmt.Println(get.Get(), get, reflect.TypeOf(get), Microsoft{1}.Do(func(n int) int { return -n }))

	for _, v := range []any{c.System(), *c.System(), g, &g, Microsoft{3}, d, op, e.System, api.Grid{}} {
		_, isSystem := v.(sys.System)
		_, stringer := v.(fmt.Stringer)
		t := reflect.TypeOf(v)
		fmt.Println(t, t.Kind(), t.NumMethod(), isSystem, stringer)
	}

	select {
	case f := <-c.Later(func() string { return "selected" }):
		fmt.Println(f())
	case <-time.After(10 * time.Second):
		fmt.Println("timeout")
	}

	alias.Aliases()
	dotted.Values()
	renamed()
}
