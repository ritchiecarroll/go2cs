package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"
)

// protobuf's message shape: the first field is a MessageState, and the runtime works on `type messageState MessageState`
// through `(*messageState)(unsafe.Pointer(m))`, whose pointer() is the base every field offset is added to.
type DoNotCompare [0]func()
type DoNotCopy [0]sync.Mutex
type Info struct{ n int }
type MessageState struct {
	DoNotCompare
	DoNotCopy
	info *Info
}
type messageState MessageState

type msg struct {
	state MessageState
	Name  *string
	Deps  []string
	Opt   *msg
	Kids  []*msg
	cache int32
}

type pointer struct{ p unsafe.Pointer }

func (p pointer) Apply(f uintptr) pointer { return pointer{p: unsafe.Add(p.p, f)} }
func (p pointer) Elem() pointer           { return pointer{p: *(*unsafe.Pointer)(p.p)} }
func (p pointer) String() *string         { return (*string)(p.p) }
func (p pointer) Int32() *int32           { return (*int32)(p.p) }
func (p pointer) Deps() *[]string         { return (*[]string)(p.p) }

func (ms *messageState) pointer() pointer { return pointer{p: unsafe.Pointer(ms)} }
func (ms *messageState) load() *Info {
	return (*Info)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&ms.info))))
}

type iface struct{ typ, data unsafe.Pointer }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func fresh() *msg {
	s, k := "top", "opt"
	return &msg{state: MessageState{info: &Info{5}}, Name: &s, Deps: []string{"d"}, Opt: &msg{Name: &k, cache: 3}, cache: 1}
}

func read(tag string, base func(m *msg) pointer) {
	var m msg
	m0 := fresh()
	try(tag+" Name", func() any { return *base(m0).Apply(unsafe.Offsetof(m.Name)).Elem().String() })
	try(tag+" nil Opt", func() any { n := &msg{}; return base(n).Apply(unsafe.Offsetof(m.Opt)).Elem().p == nil })
	try(tag+" Deps", func() any { return *base(fresh()).Apply(unsafe.Offsetof(m.Deps)).Deps() })
	try(tag+" cache", func() any { n := fresh(); *base(n).Apply(unsafe.Offsetof(m.cache)).Int32() += 4; return n.cache })
	try(tag+" Opt.Name", func() any {
		return *base(fresh()).Apply(unsafe.Offsetof(m.Opt)).Elem().Apply(unsafe.Offsetof(m.Name)).Elem().String()
	})
	try(tag+" Opt.cache", func() any {
		return *base(fresh()).Apply(unsafe.Offsetof(m.Opt)).Elem().Apply(unsafe.Offsetof(m.cache)).Int32()
	})
}

func main() {
	read("message", func(m *msg) pointer { return pointer{unsafe.Pointer(m)} })
	read("first field", func(m *msg) pointer { return pointer{unsafe.Pointer(&m.state)} })
	read("messageState", func(m *msg) pointer { return (*messageState)(unsafe.Pointer(m)).pointer() })
	read("messageState of field", func(m *msg) pointer { return (*messageState)(unsafe.Pointer(&m.state)).pointer() })
	read("messageState used", func(m *msg) pointer { ms := (*messageState)(unsafe.Pointer(m)); _ = ms.load(); return ms.pointer() })
	read("interface word", func(m *msg) pointer {
		var i any = (*messageState)(unsafe.Pointer(m))
		return pointer{(*iface)(unsafe.Pointer(&i)).data}
	})
}
