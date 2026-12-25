// Eight goroutines walk messages by field offsets while the collector runs and other pointers to the same memory come
// and go: dropped at once, held alive by another goroutine, of a neighbouring array element, of the struct around it.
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
	n       int64
}
type twin msg
type outer struct {
	head int64
	m    msg
	tail string
}
type outerTwin outer

type Pointer unsafe.Pointer
type pointer struct{ p unsafe.Pointer }

func (p pointer) Apply(f uintptr) pointer { return pointer{p: unsafe.Pointer(uintptr(p.p) + f)} }
func (p pointer) Bytes() *[]byte          { return (*[]byte)(p.p) }
func (p pointer) String() *string         { return (*string)(p.p) }
func (p pointer) Int64() *int64           { return (*int64)(p.p) }
func (s *state) pointer() pointer         { return pointer{p: unsafe.Pointer(s)} }
func stateOf(p Pointer) *state            { return (*state)(unsafe.Pointer(p)) }
func (m *msg) pointer() pointer           { return stateOf(Pointer(m)).pointer() }

var (
	offName    = unsafe.Offsetof(msg{}.name)
	offUnknown = unsafe.Offsetof(msg{}.unknown)
	offN       = unsafe.Offsetof(msg{}.n)
	offM       = unsafe.Offsetof(outer{}.m)
	szMsg      = unsafe.Sizeof(msg{})
	names      = [4]string{"e0", "e1", "e2", "e3"}
)

var number uintptr
var heldTwins [8][3]*twin
var heldOuters [8][3]*outerTwin

func note(p unsafe.Pointer) { atomic.StoreUintptr(&number, uintptr(p)) }

func guarded(f func() string) (bad string) {
	defer func() {
		if r := recover(); r != nil {
			bad = fmt.Sprint(r)
		}
	}()
	return f()
}

func run(name string, body func(g, i int) string) {
	done := make(chan bool)
	var collector sync.WaitGroup
	collector.Add(1)
	go func() {
		defer collector.Done()
		for {
			select {
			case <-done:
				return
			default:
				runtime.GC()
			}
		}
	}()
	var wg sync.WaitGroup
	var mu sync.Mutex
	bads := map[string]int{}
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 400; i++ {
				bad := guarded(func() string { return body(g, i) })
				if bad != "" {
					mu.Lock()
					bads[bad]++
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	close(done)
	collector.Wait()
	total := 0
	for _, n := range bads {
		total += n
	}
	fmt.Println(name, "bad", total, "of 3200", bads)
}

func main() {
	m := &msg{name: "ab", unknown: []byte{1, 2, 3}, sub: &msg{unknown: []byte{1}}, n: 7}
	run("A a twin dropped at once", func(g, i int) string {
		p := m.pointer()
		u := p.Apply(offUnknown).Bytes()
		s := p.Apply(offName).String()
		junk := make([]byte, 5000)
		note(unsafe.Pointer((*twin)(unsafe.Pointer(m))))
		if len(*u) != 3 || *s != "ab" || *p.Apply(offN).Int64() != 7 || len(junk) != 5000 {
			return "wrong value"
		}
		return ""
	})
	run("B a twin held by a goroutine", func(g, i int) string {
		p := m.pointer()
		u := p.Apply(offUnknown).Bytes()
		heldTwins[g][i%3] = (*twin)(unsafe.Pointer(m))
		note(unsafe.Pointer(heldTwins[g][i%3]))
		junk := make([]byte, 5000)
		if len(*u) != 3 || *p.Apply(offName).String() != "ab" || *p.Apply(offN).Int64() != 7 || heldTwins[g][(i+1)%3] != nil && heldTwins[g][(i+1)%3].n != 7 || len(junk) != 5000 {
			return "wrong value"
		}
		return ""
	})
	arr := new([4]msg)
	for k := range arr {
		arr[k] = msg{name: names[k], unknown: make([]byte, k+1), n: int64(k)}
	}
	run("C elements of an array", func(g, i int) string {
		k := (g + i) % 4
		p := (&arr[k]).pointer()
		u := p.Apply(offUnknown).Bytes()
		note(unsafe.Pointer((*twin)(unsafe.Pointer(&arr[(k+1)%4]))))
		note(unsafe.Pointer(arr))
		byStride := pointer{unsafe.Pointer(arr)}.Apply(uintptr(k)*szMsg + offN).Int64()
		junk := make([]byte, 3000)
		if len(*u) != k+1 || *p.Apply(offName).String() != names[k] || *byStride != int64(k) || *p.Apply(offN).Int64() != int64(k) || len(junk) != 3000 {
			return "wrong value"
		}
		if byStride != &arr[k].n {
			return "identity"
		}
		return ""
	})
	o := &outer{head: 1, m: msg{name: "in", unknown: []byte{1, 2}, n: 9}, tail: "t"}
	run("D a struct in a struct", func(g, i int) string {
		p := (&o.m).pointer()
		u := p.Apply(offUnknown).Bytes()
		heldOuters[g][i%3] = (*outerTwin)(unsafe.Pointer(o))
		note(unsafe.Pointer((*twin)(unsafe.Pointer(&o.m))))
		q := pointer{unsafe.Pointer(o)}.Apply(offM + offN).Int64()
		junk := make([]byte, 3000)
		if len(*u) != 2 || *p.Apply(offName).String() != "in" || *q != 9 || *p.Apply(offN).Int64() != 9 || heldOuters[g][i%3].m.n != 9 || len(junk) != 3000 {
			return "wrong value"
		}
		if q != &o.m.n {
			return "identity"
		}
		return ""
	})
	run("E identity and map keys", func(g, i int) string {
		p := m.pointer()
		u1 := p.Apply(offUnknown).Bytes()
		note(unsafe.Pointer((*twin)(unsafe.Pointer(m))))
		junk := make([]byte, 5000)
		u2 := p.Apply(offUnknown).Bytes()
		keys := map[*[]byte]int{u1: 1}
		keys[u2]++
		keys[&m.unknown]++
		if u1 != u2 || u1 != &m.unknown || len(keys) != 1 || keys[u1] != 3 || len(junk) != 5000 {
			return "identity"
		}
		return ""
	})
	run("F a new message each time", func(g, i int) string {
		f := &msg{name: names[i%4], unknown: make([]byte, i%7+1), n: int64(g*1000 + i)}
		p := f.pointer()
		u := p.Apply(offUnknown).Bytes()
		note(unsafe.Pointer((*twin)(unsafe.Pointer(f))))
		junk := make([]byte, 5000)
		if len(*u) != i%7+1 || *p.Apply(offName).String() != names[i%4] || *p.Apply(offN).Int64() != int64(g*1000+i) || len(junk) != 5000 {
			return "wrong value"
		}
		return ""
	})
}
