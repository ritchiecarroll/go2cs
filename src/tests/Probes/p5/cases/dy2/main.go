package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/binary"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"hash/maphash"
	"iter"
	"log/slog"
	"maps"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"text/tabwriter"
	"text/template"
	"time"
	"unique"
	"unsafe"
	"weak"
)

type node struct {
	next atomic.Pointer[node]
	val  int
	tag  string
}

type stack struct {
	head atomic.Pointer[node]
	n    atomic.Int64
}

func (s *stack) push(v int) {
	nd := &node{val: v, tag: fmt.Sprint("t", v)}
	for {
		h := s.head.Load()
		nd.next.Store(h)
		if s.head.CompareAndSwap(h, nd) {
			s.n.Add(1)
			return
		}
	}
}

func (s *stack) all() iter.Seq2[int, string] {
	return func(y func(int, string) bool) {
		for n := s.head.Load(); n != nil; n = n.next.Load() {
			if !y(n.val, n.tag) {
				return
			}
		}
	}
}

func lockfree() {
	var s stack
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 500 {
				s.push(g*1000 + i)
			}
		})
	}
	wg.Wait()
	sum := 0
	for v, t := range s.all() {
		if t != fmt.Sprint("t", v) {
			fmt.Println("bad", v, t)
		}
		sum += v
	}
	fmt.Println(s.n.Load(), sum)
	var up unsafe.Pointer
	a, b := &node{val: 1}, &node{val: 2}
	fmt.Println(atomic.CompareAndSwapPointer(&up, nil, unsafe.Pointer(a)), atomic.CompareAndSwapPointer(&up, unsafe.Pointer(b), nil),
		(*node)(atomic.SwapPointer(&up, unsafe.Pointer(b))).val, (*node)(atomic.LoadPointer(&up)).val)
}

type hdr struct {
	Magic uint32
	Len   uint16
	Flags uint8
	Pad   uint8
	Off   [2]uint64
}

func views() {
	b := make([]byte, 64)
	for i := range b {
		b[i] = byte(i * 3)
	}
	h := (*hdr)(unsafe.Pointer(&b[8]))
	h.Magic = 0xCAFEBABE
	h.Off[1] = 7
	fmt.Println(b[8:12], b[24:32], h.Len, unsafe.Sizeof(*h), unsafe.Offsetof(h.Off))
	u := unsafe.Slice((*uint32)(unsafe.Pointer(&b[0])), 4)
	u[1] = 0x01020304
	fmt.Println(b[4:8], len(u), cap(u))
	s := unsafe.String(&b[4], 4)
	fmt.Printf("%q %q\n", s, unsafe.Slice(unsafe.StringData("héllo"), 3))
	p := unsafe.Add(unsafe.Pointer(&b[0]), 16)
	*(*uint16)(p) = binary.NativeEndian.Uint16([]byte{9, 8})
	fmt.Println(b[16:19])
	ints := []int64{1, 2, 3}
	by := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(ints))), len(ints)*8)
	by[8] = 200
	fmt.Println(ints, bytes.Count(by, []byte{0}))
	type T struct {
		a int32
		b string
		c []int
		d *int
	}
	x := 5
	t := T{1, "z", []int{4}, &x}
	pp := (**int)(unsafe.Pointer(uintptr(unsafe.Pointer(&t)) + unsafe.Offsetof(t.d)))
	**pp = 11
	ps := (*string)(unsafe.Add(unsafe.Pointer(&t), unsafe.Offsetof(t.b)))
	*ps += "y"
	fmt.Println(x, t.b, *(*int)(unsafe.Pointer(&(*(*[]int)(unsafe.Pointer(&t.c)))[0])))
}

type ev struct {
	Name string         `json:"name"`
	At   time.Time      `json:"at"`
	Meta map[string]any `json:"meta,omitempty"`
	In   struct {
		X, Y int
		Z    *float64 `json:",omitzero"`
	} `json:"in"`
	Raw json.RawMessage `json:"raw"`
	kid
}
type kid struct {
	Kid  string
	Tags []string `json:"tags"`
}

func (k *kid) UnmarshalText(b []byte) error { k.Kid = string(b); return nil }

type ev2 struct {
	E ev
	I any
}

func codecs() {
	type plain struct {
		A int
		B map[int]string
		C []any
		D *plain
	}
	p := plain{1, map[int]string{2: "b", 1: "a"}, []any{1, "x", nil, 2.5, []int{1}}, &plain{A: 2}}
	b, err := json.MarshalIndent(p, "", " ")
	fmt.Println(string(b), err)
	var q plain
	fmt.Println(json.Unmarshal(b, &q), q.D.A, q.B, q.C)
	var e struct {
		In struct{ X, Y int }
		L  []struct{ N json.Number }
	}
	d := json.NewDecoder(strings.NewReader(`{"In":{"X":1,"Y":"s"},"L":[{"N":12e3}]}`))
	err = d.Decode(&e)
	var ute *json.UnmarshalTypeError
	fmt.Println(err, errors.As(err, &ute), e)
	var buf bytes.Buffer
	gob.Register(plain{})
	gob.Register([]int{})
	fmt.Println(gob.NewEncoder(&buf).Encode(struct{ V any }{plain{A: 7, C: []any{"g"}}}))
	var out struct{ V any }
	fmt.Println(gob.NewDecoder(&buf).Decode(&out), out.V.(plain).A, out.V.(plain).C)
}

type num interface{ ~int | ~float64 }

type agg[K comparable, V num] struct {
	m  map[K][]V
	mu sync.RWMutex
}

func (a *agg[K, V]) add(k K, v ...V) *agg[K, V] {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.m == nil {
		a.m = make(map[K][]V)
	}
	a.m[k] = append(a.m[k], v...)
	return a
}
func (a *agg[K, V]) each(less func(x, y K) int) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		a.mu.RLock()
		defer a.mu.RUnlock()
		for _, k := range slices.SortedFunc(maps.Keys(a.m), less) {
			var s V
			for _, v := range a.m[k] {
				s += v
			}
			if !yield(k, s) {
				return
			}
		}
	}
}

func gen() {
	var a agg[string, float64]
	a.add("b", 1, 2).add("a", 0.5).add("b", 4)
	for k, v := range a.each(cmp.Compare[string]) {
		fmt.Print(k, "=", v, " ")
	}
	next, stop := iter.Pull2(a.each(strings.Compare))
	k, v, ok := next()
	stop()
	_, _, ok2 := next()
	fmt.Println(k, v, ok, ok2)
	h1, h2 := unique.Make(struct {
		A string
		B int
	}{"q", 1}), unique.Make(struct {
		A string
		B int
	}{strings.ToLower("Q"), 1})
	fmt.Println(h1 == h2, h1.Value())
	var mh maphash.Hash
	mh.WriteString("abc")
	fmt.Println(mh.Sum64() == maphash.String(mh.Seed(), "abc"), maphash.Comparable(mh.Seed(), h1) == maphash.Comparable(mh.Seed(), h2))
}

func gcs() {
	keep := &node{val: 9}
	w := weak.Make(keep)
	done := make(chan int, 1)
	func() {
		tmp := &node{val: 5, tag: strings.Repeat("x", 100)}
		runtime.AddCleanup(tmp, func(i int) { done <- i }, 42)
	}()
	for range 20 {
		runtime.GC()
		select {
		case v := <-done:
			fmt.Println("cleanup", v, w.Value().val)
			runtime.KeepAlive(keep)
			return
		case <-time.After(20 * time.Millisecond):
		}
	}
	fmt.Println("no cleanup")
}

func text() {
	t := template.Must(template.New("t").Funcs(template.FuncMap{"up": strings.ToUpper}).Parse(
		`{{define "row"}}{{.Name | up}}:{{with .In}}{{.X}},{{.Y}}{{end}}{{range $i, $t := .Tags}}[{{$i}}{{$t}}]{{else}}-{{end}}{{end}}{{range .}}{{template "row" .}};{{end}}
`))
	e := ev{Name: "n1"}
	e.In.X = 3
	e.Tags = []string{"a", "b"}
	fmt.Println(t.Execute(os.Stdout, []*ev{&e, {Name: "n2"}}))
	tw := tabwriter.NewWriter(os.Stdout, 0, 8, 1, '.', tabwriter.AlignRight|tabwriter.Debug)
	fmt.Fprintln(tw, "a\tbbb\tc")
	fmt.Fprintln(tw, "aaaa\tb\tccccc")
	tw.Flush()
	l := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug, ReplaceAttr: func(g []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}})).With("svc", "x").WithGroup("g")
	l.Debug("m", "k", 1.5, "d", 3*time.Second, slog.Group("h", "z", []int{1}), "err", errors.Join(errors.New("a"), errors.New("b")))
}

func ctxs() {
	ctx, cancel := context.WithCancelCause(context.WithValue(context.Background(), "k", 3))
	stopf := context.AfterFunc(ctx, func() {})
	fmt.Println(stopf(), stopf())
	c2, c := context.WithTimeoutCause(ctx, time.Hour, errors.New("slow"))
	defer c()
	cancel(errors.New("why"))
	<-c2.Done()
	fmt.Println(c2.Err(), context.Cause(c2), c2.Value("k"), ctx)
	r := make(chan int)
	go func() { defer close(r); for i := range 3 { r <- i } }()
	for v := range r {
		fmt.Print(v, " ")
	}
	once := sync.OnceValues(func() (int, error) { return 1, errors.New("o") })
	fmt.Println(once())
	cond := sync.NewCond(&sync.Mutex{})
	ready := false
	go func() { cond.L.Lock(); ready = true; cond.L.Unlock(); cond.Broadcast() }()
	cond.L.Lock()
	for !ready {
		cond.Wait()
	}
	cond.L.Unlock()
	fmt.Println("ready")
}

func main() {
	lockfree()
	views()
	codecs()
	gen()
	gcs()
	text()
	ctxs()
}
