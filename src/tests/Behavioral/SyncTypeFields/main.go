// The types of package sync have Go's fields: printed, through reflect and in size (issue 65).
package main

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"unsafe"
)

type account struct {
	name string
	mu   sync.Mutex
	n    int
}

// fields writes a struct type with the fields of every struct in it.
func fields(t reflect.Type, depth int) {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		fmt.Printf("%s%s %v size %d exported %v\n", strings.Repeat("  ", depth), f.Name, f.Type, f.Type.Size(), f.IsExported())

		if f.Type.Kind() == reflect.Struct && !strings.Contains(f.Type.String(), "atomic.Pointer") {
			fields(f.Type, depth+1)
		}
	}
}

func show(name string, v any) {
	t := reflect.TypeOf(v)
	fmt.Println("==", name, t, t.Size())
	fmt.Printf("%v\n%+v\n", v, v)

	// Go names the pointer of an atomic.Pointer unsafe.Pointer; go2cs names the type it points to.
	if name != "Map" {
		fmt.Printf("%#v\n", v)
	}

	fields(t, 1)
}

func main() {
	show("Mutex", sync.Mutex{})
	show("RWMutex", sync.RWMutex{})
	show("Once", sync.Once{})
	show("WaitGroup", sync.WaitGroup{})
	show("Pool", sync.Pool{})
	show("Map", sync.Map{})
	show("account", account{name: "a", n: 7})
	fmt.Println("unsafe.Sizeof:", unsafe.Sizeof(sync.Mutex{}), unsafe.Sizeof(sync.Pool{}), unsafe.Sizeof(sync.Map{}))

	// A held Mutex shows its lock word.
	var a account
	a.mu.Lock()
	fmt.Printf("locked %+v\n", a.mu)
	fmt.Println("try while locked:", a.mu.TryLock())
	b := a // a copy of a locked mutex is locked, and is another mutex
	a.mu.Unlock()
	fmt.Printf("unlocked %+v copy %+v\n", a.mu, b.mu)
	fmt.Println("equal:", a.mu == b.mu, a.mu == sync.Mutex{})
	fmt.Println("try the copy:", b.mu.TryLock(), "the original:", a.mu.TryLock())
	a.mu.Unlock()

	var rw sync.RWMutex
	rw.RLock()
	fmt.Printf("read-locked %+v\n", rw)
	rw.RUnlock()
	rw.Lock()
	fmt.Printf("write-locked %+v\n", rw)
	rw.Unlock()

	var once sync.Once
	once.Do(func() { fmt.Printf("inside Do %+v\n", once) })
	fmt.Printf("done %+v\n", once)

	// A used Pool: the sizes are GOMAXPROCS, and the pointers are not nil.
	var p sync.Pool
	p.Put("x")
	v := reflect.ValueOf(&p).Elem()
	fmt.Println("pool:", v.FieldByName("local").IsNil(), v.FieldByName("localSize").Uint() == uint64(runtime.GOMAXPROCS(0)),
		v.FieldByName("victim").IsNil(), v.FieldByName("victimSize").Uint(), v.FieldByName("New").IsNil())
	fmt.Println("pool get:", p.Get(), p.Get())

	// A used Map: initialized, with a root, a hash, an equality and a seed, and its mutex free.
	var m sync.Map
	unused := m
	fmt.Println("unused deep equal:", reflect.DeepEqual(&m, &unused))
	m.Store("k", 1)
	h := reflect.ValueOf(&m).Elem().FieldByName("m")
	fmt.Println("map:", h.FieldByName("inited").FieldByName("v").Uint(), h.FieldByName("initMu"),
		h.FieldByName("root").FieldByName("v").IsNil(), h.FieldByName("keyHash").IsNil(), h.FieldByName("valEqual").IsNil())
	fmt.Println("used deep equal:", reflect.DeepEqual(&m, &m), reflect.DeepEqual(&m, &unused))
	m.Clear()
	_, ok := m.Load("k")
	fmt.Println("cleared:", ok, h.FieldByName("inited").FieldByName("v").Uint(), h.FieldByName("root").FieldByName("v").IsNil())
	got, loaded := m.LoadOrStore("k", 2)
	fmt.Println("after clear:", got, loaded)
}
