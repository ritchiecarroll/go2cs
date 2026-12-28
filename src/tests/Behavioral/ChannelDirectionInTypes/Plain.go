// A plain channel of each direction, from each place that can make one, asserted to all three types here and in another package.
package main

import (
	"encoding/json"
	"fmt"
	"reflect"

	"ChannelDirectionInTypes/lib"
)

type hub struct {
	C chan lib.Msg   `json:"-"`
	R <-chan lib.Msg `json:"-"`
	S chan<- lib.Msg `json:"-"`
	V any
	N int
}

func is(name string, v any) {
	_, b := v.(chan lib.Msg)
	_, r := v.(<-chan lib.Msg)
	_, s := v.(chan<- lib.Msg)
	k := "none"
	switch v.(type) {
	case chan<- lib.Msg:
		k = "send"
	case <-chan lib.Msg:
		k = "recv"
	case chan lib.Msg:
		k = "both"
	}
	o, ok := lib.Is(v)
	fmt.Printf("%-22s %t %t %t %s %s %s %T\n", name, b, r, s, k, o, ok, v)
}

func threeOf() (chan lib.Msg, <-chan lib.Msg, chan<- lib.Msg) {
	c := make(chan lib.Msg)
	return c, c, c
}

func of[T any]() (chan T, <-chan T, chan<- T) { c := make(chan T); return c, c, c }
func anyOf[T any](v T) any                    { return v }
func pass[T any](v T) T                       { return v }

func plain() {
	c := make(chan lib.Msg)
	var r <-chan lib.Msg = c
	var s chan<- lib.Msg = c
	is("local both", c)
	is("local recv", r)
	is("local send", s)
	a, b, d := threeOf()
	is("result both", a)
	is("result recv", b)
	is("result send", d)
	a, b, d = lib.Three()
	is("lib both", a)
	is("lib recv", b)
	is("lib send", d)
	is("lib make both", lib.MakeBoth())
	is("lib make recv", lib.MakeRecv())
	is("lib make send", lib.MakeSend())
	is("lib var", lib.Both)
	for i, v := range lib.Anys() {
		is(fmt.Sprint("lib any ", i), v)
	}
	a, b, d = lib.Of[lib.Msg]()
	is("lib generic both", a)
	is("lib generic recv", b)
	is("lib generic send", d)
	for i, v := range lib.AnyOf[lib.Msg]() {
		is(fmt.Sprint("lib generic any ", i), v)
	}
	a, b, d = of[lib.Msg]()
	is("generic both", a)
	is("generic recv", b)
	is("generic send", d)
	is("generic to any both", anyOf(c))
	is("generic to any recv", anyOf(r))
	is("generic to any send", anyOf(s))
	is("generic lib recv", anyOf(lib.MakeRecv()))
	is("generic pass", pass(lib.MakeSend()))
	h := lib.NewHub()
	is("field both", h.C)
	is("field recv", h.R)
	is("field send", h.S)
	hv := reflect.ValueOf(h).Elem()
	for i := range 3 {
		is("reflect field "+hv.Type().Field(i).Name, hv.Field(i).Interface())
	}
	for _, dir := range []reflect.ChanDir{reflect.BothDir, reflect.RecvDir, reflect.SendDir} {
		t := reflect.ChanOf(dir, reflect.TypeOf(lib.Msg{}))
		if dir == reflect.BothDir {
			is("reflect.MakeChan", reflect.MakeChan(t, 1).Interface())
		}
		is("reflect convert "+dir.String(), reflect.ValueOf(c).Convert(t).Interface())
		is("reflect zero "+dir.String(), reflect.Zero(t).Interface())
		p := reflect.New(t)
		p.Elem().Set(reflect.ValueOf(c))
		is("reflect new "+dir.String(), p.Elem().Interface())
	}
	is("reflect MakeChan type", reflect.MakeChan(reflect.TypeOf(c), 0).Interface())
	is("reflect call", reflect.ValueOf(lib.MakeRecv).Call(nil)[0].Interface())
	out := reflect.ValueOf(lib.Three).Call(nil)
	for i := range out {
		is(fmt.Sprint("reflect call ", i), out[i].Interface())
	}
	j := hub{C: c, R: c, S: c, V: r}
	if err := json.Unmarshal([]byte(`{"N":3}`), &j); err != nil {
		fmt.Println(err)
	}
	is("json both", j.C)
	is("json recv", j.R)
	is("json send", j.S)
	is("json any", j.V)
	for i, v := range []any{lib.MakeRecv(), lib.MakeSend(), lib.MakeBoth()} {
		is(fmt.Sprint("element ", i), v)
	}
	m := map[string]<-chan lib.Msg{"a": c}
	is("map value", m["a"])
	is("map miss", m["b"])
	rs := []<-chan lib.Msg{lib.MakeBoth(), nil}
	is("slice elem", rs[0])
	is("slice nil", rs[1])
	cc := make(chan (<-chan lib.Msg), 1)
	cc <- c
	is("received", <-cc)
	is("deref", *&r)
	is("nil both", (chan lib.Msg)(nil))
	is("nil recv", (<-chan lib.Msg)(nil))
	f := func() any { return lib.MakeRecv() }
	is("returned as any", f())
	g := func() (any, error) { return lib.MakeSend(), nil }
	v, _ := g()
	is("returned of two", v)
	is("method value", h.Recv())
	x, y := lib.MakeRecv(), any(lib.MakeSend())
	is("define", x)
	is("define any", y)
	var z any
	z, _ = lib.MakeRecv(), 1
	is("assign", z)
}
