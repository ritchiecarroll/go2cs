// TokenOwnerUnderCollection: a message walked by field offsets, as protobuf does, by eight goroutines, while the collector
// runs and pointers to other views of the message come and go.
package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"
)

type State struct {
	_    [0]func()
	info unsafe.Pointer
}
type state State

type msg struct {
	state   State
	name    string
	unknown []byte
	sub     *msg
	list    []*msg
	i       any
}
type Pointer unsafe.Pointer
type pointer struct{ p unsafe.Pointer }

func (p pointer) Apply(f uintptr) pointer { return pointer{p: unsafe.Pointer(uintptr(p.p) + f)} }
func (p pointer) Bytes() *[]byte          { return (*[]byte)(p.p) }
func (p pointer) Elem() pointer           { return pointer{p: *(*unsafe.Pointer)(p.p)} }
func (p pointer) String() *string         { return (*string)(p.p) }
func (s *state) pointer() pointer         { return pointer{p: unsafe.Pointer(s)} }
func stateOf(p Pointer) *state            { return (*state)(unsafe.Pointer(p)) }
func (m *msg) pointer() pointer           { return stateOf(Pointer(m)).pointer() }

type twin msg

var sink []byte
var number uintptr

// passing takes the number of a view that is garbage at once.
func passing(m *msg) {
	atomic.StoreUintptr(&number, uintptr(unsafe.Pointer((*twin)(unsafe.Pointer(m)))))
}

func walk(m *msg) (n int, bad string) {
	defer func() {
		if r := recover(); r != nil {
			bad = fmt.Sprint(r)
		}
	}()
	var x msg
	p := m.pointer()
	for i := 0; i < 20; i++ {
		u := p.Apply(unsafe.Offsetof(x.unknown)).Bytes()
		sink = make([]byte, 5000)
		if i%4 == 0 {
			passing(m)
		}
		if u != nil {
			n += len(*u)
		}
		n += len(*p.Apply(unsafe.Offsetof(x.name)).String())
		if q := p.Apply(unsafe.Offsetof(x.sub)).Elem(); q.p != nil {
			n += len(*q.Apply(unsafe.Offsetof(x.unknown)).Bytes())
		}
	}
	return
}

// direct reaches the message through its first field alone: no pointer to the message was ever converted.
func direct(m *msg) (int, string) {
	p := (*state)(unsafe.Pointer(m)).pointer()
	return len(*p.Apply(unsafe.Offsetof(m.unknown)).Bytes()), *p.Apply(unsafe.Offsetof(m.name)).String()
}

func main() {
	fmt.Println(direct(&msg{name: "direct", unknown: []byte{1}}))
	done := make(chan bool)
	go func() {
		for {
			select {
			case <-done:
				return
			default:
				runtime.GC()
			}
		}
	}()
	m := &msg{name: "ab", unknown: []byte{1, 2, 3}, sub: &msg{unknown: []byte{1}}}
	var wg sync.WaitGroup
	var mu sync.Mutex
	bads := map[string]int{}
	total := 0
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				n, bad := walk(m)
				mu.Lock()
				total += n
				if bad != "" {
					bads[bad]++
				} else if n != 120 {
					bads[fmt.Sprint("n ", n)]++
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	close(done)
	fmt.Println(total == 8*500*120, bads)
}
