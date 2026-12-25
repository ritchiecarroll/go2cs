package main

import (
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"rvtwo/lib"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name+": panic:", r)
		}
	}()
	fmt.Println(name+":", f())
}

type mine lib.T
type num2 lib.Num

func foreign() {
	try("foreign", func() string {
		t := lib.New()
		m := (*mine)(t)
		(*lib.T)(m).Port = 81
		(*lib.T)(m).Host += "x"
		(*lib.T)(m).H.Add(3)
		(*lib.T)(m).H.N++
		(*lib.T)(m).Arr[1].N = 7
		(*lib.T)(m).Arr[2].Add(4)
		(*lib.T)(m).K++
		(*lib.T)(m).P.Add(1)
		(*lib.T)(m).Level = 9
		(*lib.T)(m).Core.Up()
		(*lib.T)(m).Names[1] = "nm"
		(*lib.T)(m).Mutex.Lock()
		(*lib.T)(m).Mutex.Unlock()
		(*lib.T)(m).Lock()
		(*lib.T)(m).Unlock()
		return fmt.Sprint(t.Port, t.Host, t.H, t.Arr, t.K, t.P.N, (*lib.T)(m).Core.Level, (*lib.T)(m).Fn(4), (*lib.T)(m).When, (*lib.T)(m).Cb == nil, (*lib.T)(m).Addr(),
			(*lib.Alias)(m).Extra[1], (*lib.T)(m).Names, t.Level)
	})
	try("foreign over", func() string {
		t := lib.New()
		(*lib.Over)(t).H.N = 12
		(*lib.Over)(t).K = 8
		(*lib.Over)(t).Port = 5
		n := &lib.Num{1, 2}
		(*lib.Over2)(n).X = 3
		(*lib.Num)((*lib.Over2)(n)).Y++
		(*num2)(n).Y *= 2
		return fmt.Sprint(t.H, t.K, (*lib.Over)(t).Port, *n, (*num2)(n).X)
	})
	try("foreign generic", func() string {
		g := &lib.Gen[string, int]{Key: "k", M: map[string]int{}}
		type mg lib.Gen[string, int]
		h := (*mg)(g)
		(*lib.Gen[string, int])(h).Vals = append((*lib.Gen[string, int])(h).Vals, 4)
		(*lib.Gen[string, int])(h).M["a"] = 2
		(*lib.Gen[string, int])(h).Key += "2"
		return fmt.Sprint(g.Key, g.Vals, g.M, (*lib.Gen[string, int])(h).Next == nil)
	})
	try("std net", func() string {
		a := &net.TCPAddr{IP: net.IPv4(1, 2, 3, 4), Port: 5}
		(*net.UDPAddr)(a).Port++
		(*net.UDPAddr)(a).Zone = "z"
		return fmt.Sprint((*net.UDPAddr)(a).IP, (*net.UDPAddr)(a).Port, (*net.UDPAddr)(a).Zone)
	})
	try("std others", func() string {
		type myCmd exec.Cmd
		c := (*myCmd)(&exec.Cmd{Path: "p", Args: []string{"a"}})
		(*exec.Cmd)(c).Dir = "d"
		(*exec.Cmd)(c).Args = append((*exec.Cmd)(c).Args, "b")
		type myTimer time.Timer
		tm := (*myTimer)(time.NewTimer(time.Millisecond))
		<-(*time.Timer)(tm).C
		type ms runtime.MemStats
		var s ms
		runtime.ReadMemStats((*runtime.MemStats)(&s))
		(*runtime.MemStats)(&s).NumGC = 3
		var ra syscall.RawSockaddrAny
		(*syscall.RawSockaddrInet4)(unsafe.Pointer(&ra)).Port = 0x1234
		(*syscall.RawSockaddrInet4)(unsafe.Pointer(&ra)).Family = 2
		return fmt.Sprint((*exec.Cmd)(c).Path, (*exec.Cmd)(c).Dir, (*exec.Cmd)(c).Args, s.NumGC, ra.Addr.Family, (*syscall.RawSockaddrInet4)(unsafe.Pointer(&ra)).Port)
	})
	try("sockaddr array", func() string {
		var ra syscall.RawSockaddrAny
		pp := (*syscall.RawSockaddrInet4)(unsafe.Pointer(&ra))
		pp.Addr = [4]byte{1, 2, 3, 4}
		return fmt.Sprint((*syscall.RawSockaddrInet4)(unsafe.Pointer(&ra)).Addr, (*syscall.RawSockaddrInet4)(unsafe.Pointer(&ra)).Addr[2])
	})
}

type row struct {
	cells [2]int
	name  string
}
type tbl struct {
	r    row
	rs   [2]row
	mu   sync.Mutex
	rw   sync.RWMutex
	n    atomic.Int32
	raw  int32
	once sync.Once
	wg   sync.WaitGroup
	fp   *func() int
	next *tbl
}
type tblView struct {
	r    row
	rs   [2]row
	mu   sync.Mutex
	rw   sync.RWMutex
	n    atomic.Int32
	raw  int32
	once sync.Once
	wg   sync.WaitGroup
	fp   *func() int
	next *tblView
}

func byValue(r row) row          { r.cells[0] = 100; return r }
func retRow(t *tbl) row          { return (*tblView)(unsafe.Pointer(t)).r }
func retArr(t *tbl) [2]row       { return (*tblView)(unsafe.Pointer(t)).rs }
func two(t *tbl) (row, [2]int)   { return (*tblView)(unsafe.Pointer(t)).r, (*tblView)(unsafe.Pointer(t)).r.cells }
func variadic(rs ...any) (n int) { r := rs[0].(row); r.cells[1] = 77; return len(rs) }

func copies() {
	try("copies", func() string {
		t := &tbl{r: row{[2]int{1, 2}, "n"}}
		a := (*tblView)(unsafe.Pointer(t)).r
		a.cells[0] = 50
		b := byValue((*tblView)(unsafe.Pointer(t)).r)
		c := retRow(t)
		c.cells[0] = 51
		d := retArr(t)
		d[0].cells[0] = 52
		e, f := two(t)
		e.cells[0], f[1] = 53, 54
		var i any = (*tblView)(unsafe.Pointer(t)).r
		s := []row{(*tblView)(unsafe.Pointer(t)).r}
		s[0].cells[0] = 55
		m := map[string]row{"k": (*tblView)(unsafe.Pointer(t)).r}
		ch := make(chan row, 1)
		ch <- (*tblView)(unsafe.Pointer(t)).r
		st := struct{ r row }{(*tblView)(unsafe.Pointer(t)).r}
		st.r.cells[0] = 56
		variadic((*tblView)(unsafe.Pointer(t)).r)
		func(r row) { r.cells[1] = 57 }((*tblView)(unsafe.Pointer(t)).r)
		t.r.cells[1] = 9
		g := <-ch
		(*tblView)(unsafe.Pointer(t)).rs[1] = (*tblView)(unsafe.Pointer(t)).r
		t.r.cells[0] = 1000
		(*tblView)(unsafe.Pointer(t)).rs[0], (*tblView)(unsafe.Pointer(t)).rs[1] = (*tblView)(unsafe.Pointer(t)).rs[1], (*tblView)(unsafe.Pointer(t)).rs[0]
		return fmt.Sprint(t.r, t.rs, a, b, i, m, g, st, (*tblView)(unsafe.Pointer(t)).rs == t.rs)
	})
	try("locks", func() string {
		t := &tbl{}
		var wg sync.WaitGroup
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 0; j < 1000; j++ {
					(*tblView)(unsafe.Pointer(t)).mu.Lock()
					(*tblView)(unsafe.Pointer(t)).raw++
					(*tblView)(unsafe.Pointer(t)).mu.Unlock()
					(*tblView)(unsafe.Pointer(t)).n.Add(1)
				}
				func() {
					(*tblView)(unsafe.Pointer(t)).rw.RLock()
					defer (*tblView)(unsafe.Pointer(t)).rw.RUnlock()
					(*tblView)(unsafe.Pointer(t)).once.Do(func() { atomic.AddInt32(&(*tblView)(unsafe.Pointer(t)).raw, 1) })
				}()
			}()
		}
		wg.Wait()
		return fmt.Sprint((*tblView)(unsafe.Pointer(t)).raw, (*tblView)(unsafe.Pointer(t)).n.Load(), t.n.Load(), (*tblView)(unsafe.Pointer(t)).mu.TryLock())
	})
	try("chain", func() string {
		f := func() int { return 6 }
		t := &tbl{next: &tbl{r: row{name: "2"}}, fp: &f}
		(*tblView)(unsafe.Pointer(t)).next.r.name += "b"
		(*tblView)(unsafe.Pointer((*tblView)(unsafe.Pointer(t)).next)).raw = 4
		(*tblView)(unsafe.Pointer(t)).next = (*tblView)(unsafe.Pointer(t)).next.next
		return fmt.Sprint(t.next == nil, (*(*tblView)(unsafe.Pointer(t)).fp)())
	})
}

type strHdr struct {
	p *byte
	n int
}
type sliHdr struct {
	p    *byte
	n, c int
}
type strU struct {
	p unsafe.Pointer
	n int
}
type sliP struct {
	p    uintptr
	n, c int
}
type eface struct{ typ, data unsafe.Pointer }
type efaceU struct{ typ, data uintptr }

func headers() {
	try("string header", func() string { s := "hello"; return fmt.Sprint((*strU)(unsafe.Pointer(&s)).n, *(*byte)((*strU)(unsafe.Pointer(&s)).p)) })
	try("string header, byte pointer", func() string { s := "hello"; return fmt.Sprint((*strHdr)(unsafe.Pointer(&s)).n, *(*strHdr)(unsafe.Pointer(&s)).p) })
	try("string header store", func() string { s := "hello"; (*strHdr)(unsafe.Pointer(&s)).n = 2; return s })
	try("slice header, byte pointer", func() string { s := []byte("hello"); return fmt.Sprint((*sliHdr)(unsafe.Pointer(&s)).n, (*sliHdr)(unsafe.Pointer(&s)).c >= 5, *(*sliHdr)(unsafe.Pointer(&s)).p) })
	try("slice header store", func() string { s := []byte("hello"); (*sliHdr)(unsafe.Pointer(&s)).n = 3; return string(s) })
	try("slice header, uintptr", func() string { s := []int{1, 2, 3}; return fmt.Sprint((*sliP)(unsafe.Pointer(&s)).n, (*sliP)(unsafe.Pointer(&s)).p != 0) })
	try("slice header uintptr store", func() string { s := []int{1, 2, 3}; (*sliP)(unsafe.Pointer(&s)).n = 1; return fmt.Sprint(s) })
	try("eface", func() string { n := 5; var i any = &n; return fmt.Sprint(*(*int)((*eface)(unsafe.Pointer(&i)).data), (*eface)(unsafe.Pointer(&i)).typ != nil) })
	try("eface value", func() string { var i any = 5; return fmt.Sprint(*(*int)((*eface)(unsafe.Pointer(&i)).data)) })
	try("eface types", func() string { var i, j any = 5, 6; return fmt.Sprint((*eface)(unsafe.Pointer(&i)).typ == (*eface)(unsafe.Pointer(&j)).typ, (*efaceU)(unsafe.Pointer(&i)).typ == (*efaceU)(unsafe.Pointer(&j)).typ) })
	try("eface store", func() string { a, b := 1, 2; var i any = &a; (*eface)(unsafe.Pointer(&i)).data = unsafe.Pointer(&b); return fmt.Sprint(*i.(*int)) })
	try("array as struct", func() string { a := [4]uint32{1, 2, 3, 4}; (*struct4)(unsafe.Pointer(&a)).c = 30; return fmt.Sprint(a, (*struct4)(unsafe.Pointer(&a)).b) })
	try("scalar as struct", func() string { var u uint64 = 0x1122334455667788; (*halves)(unsafe.Pointer(&u)).hi = 1; return fmt.Sprintf("%x %x", u, (*halves)(unsafe.Pointer(&u)).lo) })
	try("struct as scalar struct", func() string { f := lib.Num{1, 2}; (*bits)(unsafe.Pointer(&f)).x |= 1 << 63; return fmt.Sprint(f, (*bits)(unsafe.Pointer(&f)).y) })
}

type struct4 struct{ a, b, c, d uint32 }
type halves struct{ lo, hi uint32 }
type bits struct{ x, y uint64 }

func speed() {
	buf := make([]byte, 64)
	q := unsafe.Pointer(&buf[0])
	w := &tbl{}
	loop := func(name string, f func(int)) {
		f(200000)
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		t := time.Now()
		f(2000000)
		d := time.Since(t)
		runtime.ReadMemStats(&b)
		println("SPEED", name, int(d.Nanoseconds()/2000000), "ns", int((b.TotalAlloc-a.TotalAlloc)/2000000), "B")
	}
	loop("native", func(n int) {
		for i := 0; i < n; i++ {
			(*struct4)(q).c += uint32(i)
		}
	})
	loop("managed", func(n int) {
		for i := 0; i < n; i++ {
			(*tblView)(unsafe.Pointer(w)).raw += int32(i)
		}
	})
	loop("same type", func(n int) {
		for i := 0; i < n; i++ {
			(*tbl)(w).raw += int32(i)
		}
	})
}

var initial = (*struct4)(unsafe.Pointer(&seed)).b
var seed = [4]uint32{1, 22, 3, 4}

func main() {
	foreign()
	copies()
	headers()
	fmt.Println("package variable:", initial)
	speed()
}
