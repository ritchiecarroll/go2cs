package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"sync"
	"sync/atomic"
)

type in[T any] struct {
	A int
	X T
}

var ptr = regexp.MustCompile(`0x[0-9a-f]{4,}|0xc[0-9a-f]+`)

func show(name string, p any) {
	v := reflect.ValueOf(p).Elem()
	t := v.Type()
	for _, f := range []string{"%v", "%+v", "%#v"} {
		fmt.Printf("%s %s %s\n", name, f, ptr.ReplaceAllString(fmt.Sprintf(f, p), "PTR"))
	}
	fmt.Printf("%s NumField %d", name, t.NumField())
	for i := range t.NumField() {
		f := t.Field(i)
		fmt.Printf(" %s:%v", f.Name, f.Type)
	}
	fmt.Println()
	j, err := json.Marshal(p)
	fmt.Println(name, "json", string(j), err)
	fmt.Println(name, "size", t.Size(), "zero", v.IsZero(), "cmp", t.Comparable())
}

func main() {
	show("Mutex", new(sync.Mutex))
	show("RWMutex", new(sync.RWMutex))
	show("Once", new(sync.Once))
	show("WaitGroup", new(sync.WaitGroup))
	show("Cond", new(sync.Cond))
	show("Pool", new(sync.Pool))
	show("Map", new(sync.Map))
	show("Int32", new(atomic.Int32))
	show("Int64", new(atomic.Int64))
	show("Uint64", new(atomic.Uint64))
	show("Bool", new(atomic.Bool))
	show("Value", new(atomic.Value))
	show("Pointer", new(atomic.Pointer[int]))
	show("in.Mutex", &in[sync.Mutex]{A: 1})
	show("in.Once", &in[sync.Once]{A: 1})
	show("in.Int64", &in[atomic.Int64]{A: 1})
	show("in.WaitGroup", &in[sync.WaitGroup]{A: 1})

	var mu sync.Mutex
	mu.Lock()
	var rw sync.RWMutex
	rw.RLock()
	var o sync.Once
	o.Do(func() {})
	var wg sync.WaitGroup
	wg.Add(2)
	var i64 atomic.Int64
	i64.Store(7)
	var b atomic.Bool
	b.Store(true)
	var val atomic.Value
	val.Store("s")
	var m sync.Map
	m.Store("k", 1)
	show("used Mutex", &mu)
	show("used RWMutex", &rw)
	show("used Once", &o)
	show("used WaitGroup", &wg)
	show("used Int64", &i64)
	show("used Bool", &b)
	show("used Value", &val)
	show("cond", &struct{ C *sync.Cond }{nil})
}
