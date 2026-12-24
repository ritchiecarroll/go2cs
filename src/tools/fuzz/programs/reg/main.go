package main

import (
	"crypto/sha256"
	"fmt"
	"reflect"
)

// dig and fx: a container keyed by result types, filled from constructors, read by the parameter types of an invoked func.
type container map[reflect.Type]reflect.Value

func (c container) provide(ctor any) {
	v := reflect.ValueOf(ctor)
	for i := range v.Type().NumIn() {
		if _, ok := c[v.Type().In(i)]; !ok {
			fmt.Println("  provide: missing", v.Type().In(i))
			return
		}
	}
	var in []reflect.Value
	for i := range v.Type().NumIn() {
		in = append(in, c[v.Type().In(i)])
	}
	for _, o := range v.Call(in) {
		c[o.Type()] = o
	}
}

func (c container) provideByOut(ctor any) {
	v := reflect.ValueOf(ctor)
	out := v.Call(nil)
	for i := range out {
		c[v.Type().Out(i)] = out[i]
	}
}

func (c container) invoke(name string, f any) {
	v := reflect.ValueOf(f)
	var in []reflect.Value
	for i := range v.Type().NumIn() {
		a, ok := c[v.Type().In(i)]
		if !ok {
			fmt.Println(name, "missing", v.Type().In(i))
			return
		}
		in = append(in, a)
	}
	v.Call(in)
}

type Hasher func([]byte) [32]byte
type Digest [32]byte

type Module struct{ n int }

func (m *Module) NewHash() func([]byte) [32]byte { return sha256.Sum256 }
func (m *Module) NewKey() [4]byte                { return [4]byte{1, 2, 3, byte(m.n)} }
func (m *Module) Use(h func([]byte) [32]byte)    { fmt.Printf("  method used %x\n", h(nil)[0]) }
func (m *Module) UseKey(k [4]byte)               { fmt.Println("  method key", k) }

func own(b []byte) [32]byte         { return [32]byte{0xe3, 0xb0, byte(len(b))} }
func newOwn() func([]byte) [32]byte { return own }

type App struct{ *Module }

func newHash() func([]byte) [32]byte           { return sha256.Sum256 }
func newNamed() Hasher                         { return sha256.Sum256 }
func newDigest(h func([]byte) [32]byte) Digest { return h(nil) }

// a registry of handlers by the type of the handler: `Register(func(Event))`, looked up from another func value.
var handlers = map[reflect.Type]string{}

func register(name string, f any)      { handlers[reflect.TypeOf(f)] = name }
func find(what string, t reflect.Type) { fmt.Printf("%s %q\n", what, handlers[t]) }

type Svc struct{ Module }

func (s *Svc) OnKey(k [4]byte) bool      { return k[0] == 1 }
func (s Svc) OnVal(k [4]byte) bool       { return k[0] == 1 }
func (m *Module) OnUp(k [4]byte) bool    { return k[0] == 1 }
func onKey(k [4]byte) bool               { return true }
func onKeys(a [4]byte, b ...[4]byte) int { return 0 }

func main() {
	use := func(h func([]byte) [32]byte) { fmt.Printf("  used %x\n", h(nil)[0]) }
	key := func(k [4]byte) { fmt.Println("  key", k) }
	m := &Module{7}
	app := App{m}
	for _, p := range []struct {
		name string
		ctor any
	}{
		{"own func", newOwn}, {"func", newHash}, {"literal", func() func([]byte) [32]byte { return newHash() }}, {"method value", m.NewHash},
		{"promoted method value", app.NewHash}, {"reflect method", reflect.ValueOf(m).MethodByName("NewHash").Interface()},
		{"key method value", m.NewKey}, {"key literal", func() [4]byte { return m.NewKey() }},
	} {
		for i, fill := range []func(container, any){container.provide, container.provideByOut} {
			fmt.Println(p.name, i)
			c := container{}
			fill(c, p.ctor)
			c.invoke(" use", use)
			c.invoke(" m.Use", m.Use)
			c.invoke(" app.Use", app.Use)
			c.invoke(" key", key)
			c.invoke(" m.UseKey", m.UseKey)
			c.provide(newDigest)
			c.invoke(" digest", func(d Digest) { fmt.Printf("  digest %x\n", d[:2]) })
		}
	}
	c := container{}
	c.provide(newNamed)
	c.invoke("named", func(h Hasher) { fmt.Printf("  named %x\n", h(nil)[0]) })

	s := &Svc{}
	register("func", onKey)
	register("variadic", onKeys)
	find("func", reflect.TypeOf(onKey))
	find("literal", reflect.TypeOf(func([4]byte) bool { return false }))
	find("method value", reflect.TypeOf(s.OnKey))
	find("value method value", reflect.TypeOf(s.OnVal))
	find("promoted method value", reflect.TypeOf(s.OnUp))
	find("nil func", reflect.TypeOf((func([4]byte) bool)(nil)))
	find("TypeFor", reflect.TypeFor[func([4]byte) bool]())
	find("ptr elem", reflect.TypeOf((*func([4]byte) bool)(nil)).Elem())
	find("Value.Method", reflect.ValueOf(s).MethodByName("OnKey").Type())
	find("Value.Method up", reflect.ValueOf(s).MethodByName("OnUp").Type())
	find("struct field", reflect.TypeOf(struct{ F func([4]byte) bool }{}).Field(0).Type)
	find("variadic nil", reflect.TypeOf((func([4]byte, ...[4]byte) int)(nil)))
	find("MakeFunc", reflect.MakeFunc(reflect.TypeOf(onKey), nil).Type())
	find("FuncOf", reflect.FuncOf([]reflect.Type{reflect.TypeOf([4]byte{})}, []reflect.Type{reflect.TypeOf(true)}, false))

	// the same, registered from the nil func and from a method value
	for i, f := range []any{(func([4]byte) bool)(nil), s.OnKey} {
		name := []string{"nil", "method value"}[i]
		clear(handlers)
		register("by "+name, f)
		find("  by "+name+": func", reflect.TypeOf(onKey))
		find("  by "+name+": method value", reflect.TypeOf(s.OnKey))
		find("  by "+name+": nil", reflect.TypeOf((func([4]byte) bool)(nil)))
	}

	// testify's mock: an argument compared by its type's name, and a matcher's own argument type.
	matcher := reflect.ValueOf(func(k [4]byte) bool { return k[0] == 1 })
	arg := reflect.ValueOf(m.NewKey())
	fmt.Println(matcher.Type().In(0) == arg.Type(), arg.Type().AssignableTo(matcher.Type().In(0)), matcher.Call([]reflect.Value{arg})[0])
	fmt.Println(reflect.TypeOf(onKey), reflect.TypeOf(s.OnKey), reflect.TypeOf((func([4]byte) bool)(nil)))
	mv := reflect.ValueOf(s.OnKey)
	fmt.Println(mv.Type().In(0) == arg.Type(), mv.Call([]reflect.Value{arg})[0])
}
